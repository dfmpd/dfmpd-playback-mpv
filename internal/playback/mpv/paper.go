// SPDX-FileCopyrightText: 2026 dot-1245
// SPDX-License-Identifier: AGPL-3.0-or-later

package mpv

import (
	"context"
	"math"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/dfmpd/dfmpd-playback-mpv/internal/playback"
)

// Paper retains the plugin session but launches mpvpaper only for actual media.
// mpvpaper requires an initial file and forces idle=no, unlike ordinary mpv.
// Stop therefore removes/reaps the wallpaper process, not a dummy input.
type Paper struct {
	executable, output string
	gate               chan struct{}
	active             *Adapter
	volume             float64
	endReason          string
	failure            *playback.Error
	closed             bool
	closeErr           error
}

func OpenPaper(executable, output string) (*Paper, error) {
	path, e := exec.LookPath(executable)
	if e != nil || output == "" || len(output) > 256 || strings.ContainsAny(output, "\r\n\x00") {
		return nil, &playback.Error{Code: playback.InvalidInput, Message: "mpvpaper executable and output are required"}
	}
	home, e := os.UserHomeDir()
	if e != nil {
		return nil, &playback.Error{Code: playback.Unavailable, Message: "cannot inspect mpvpaper configuration"}
	}
	for _, name := range []string{"pauselist", "stoplist"} {
		info, e := os.Stat(filepath.Join(home, ".config", "mpvpaper", name))
		if e == nil && info.Size() > 0 {
			return nil, &playback.Error{Code: playback.Rejected, Message: "mpvpaper watch lists conflict with Core-owned playback controls"}
		}
		if e != nil && !os.IsNotExist(e) {
			return nil, &playback.Error{Code: playback.Unavailable, Message: "cannot inspect mpvpaper watch lists"}
		}
	}
	return &Paper{executable: path, output: output, gate: make(chan struct{}, 1), volume: 100}, nil
}

func (p *Paper) run(ctx context.Context, fn func(context.Context) error) error {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	select {
	case p.gate <- struct{}{}:
	case <-ctx.Done():
		return translate(ctx.Err())
	}
	defer func() { <-p.gate }()
	if p.closed {
		return &playback.Error{Code: playback.Closed, Message: "wallpaper Playback is closed"}
	}
	if e := ctx.Err(); e != nil {
		return translate(e)
	}
	return fn(ctx)
}

func validInput(input playback.Input) bool {
	if input.Kind == "http" {
		u, e := url.Parse(input.Location)
		return e == nil && u.Host != "" && u.User == nil && (u.Scheme == "http" || u.Scheme == "https")
	}
	if input.Kind != "" && input.Kind != "local-file" {
		return false
	}
	info, e := os.Stat(input.Location)
	return e == nil && info.Mode().IsRegular()
}
func (p *Paper) Play(ctx context.Context, in playback.Input) error { return p.load(ctx, in, false) }
func (p *Paper) PlayPaused(ctx context.Context, in playback.Input) error {
	return p.load(ctx, in, true)
}
func (p *Paper) load(ctx context.Context, in playback.Input, paused bool) error {
	if !validInput(in) {
		return &playback.Error{Code: playback.InvalidInput, Message: "invalid wallpaper input"}
	}
	return p.run(ctx, func(ctx context.Context) error {
		if p.active != nil {
			select {
			case <-p.active.Done():
				if e := p.active.Close(); e != nil {
					return e
				}
				p.active = nil
			default:
			}
		}
		p.failure = nil
		p.endReason = ""
		if p.active == nil {
			a, e := open(ctx, launch{executable: p.executable, paper: true, output: p.output, initial: in.Location, paused: paused, volume: p.volume})
			if e != nil {
				return e
			}
			p.active = a
			return nil
		}
		if paused {
			return p.active.PlayPaused(ctx, in)
		}
		return p.active.Play(ctx, in)
	})
}
func (p *Paper) Pause(ctx context.Context) error {
	return p.run(ctx, func(ctx context.Context) error {
		if p.active == nil {
			return nil
		}
		return p.active.Pause(ctx)
	})
}
func (p *Paper) Resume(ctx context.Context) error {
	return p.run(ctx, func(ctx context.Context) error {
		if p.active == nil {
			return nil
		}
		return p.active.Resume(ctx)
	})
}
func (p *Paper) Stop(ctx context.Context) error {
	return p.run(ctx, func(context.Context) error {
		if p.active != nil {
			if e := p.active.Close(); e != nil {
				return e
			}
			p.active = nil
		}
		p.failure = nil
		p.endReason = "stop"
		return nil
	})
}
func (p *Paper) Seek(ctx context.Context, seconds float64) error {
	return p.run(ctx, func(ctx context.Context) error {
		if p.active == nil {
			return &playback.Error{Code: playback.Rejected, Message: "no wallpaper media loaded"}
		}
		return p.active.Seek(ctx, seconds)
	})
}
func (p *Paper) SetVolume(ctx context.Context, value float64) error {
	if math.IsNaN(value) || math.IsInf(value, 0) || value < 0 || value > 100 {
		return &playback.Error{Code: playback.InvalidInput, Message: "invalid volume"}
	}
	return p.run(ctx, func(ctx context.Context) error {
		if p.active != nil {
			if e := p.active.SetVolume(ctx, value); e != nil {
				return e
			}
		}
		p.volume = value
		return nil
	})
}
func (p *Paper) Status(ctx context.Context) (playback.Status, error) {
	var status playback.Status
	e := p.run(ctx, func(ctx context.Context) error {
		if p.active != nil {
			exited := false
			select {
			case <-p.active.Done():
				exited = true
			default:
			}
			if !exited {
				var e error
				status, e = p.active.Status(ctx)
				if e == nil && !(status.Idle && status.EndReason == "eof") {
					if status.Volume != nil {
						p.volume = *status.Volume
					}
					return nil
				}
				if e != nil {
					select {
					case <-p.active.Done():
						exited = true
					default:
						return e
					}
				}
			}
			if exited {
				select {
				case <-p.active.probe.readDone:
				case <-ctx.Done():
					return translate(ctx.Err())
				}
			}
			p.active.probe.eventMu.Lock()
			reason := p.active.probe.endReason
			p.active.probe.eventMu.Unlock()
			if e := p.active.Close(); e != nil {
				return e
			}
			p.active = nil
			if reason == "eof" {
				p.endReason = "eof"
			} else {
				p.failure = &playback.Error{Code: playback.Unavailable, Message: "wallpaper engine exited unexpectedly"}
			}
		}
		volume := p.volume
		status = playback.Status{State: playback.Idle, Idle: true, Volume: &volume, EndReason: p.endReason}
		if p.failure != nil {
			status.State = playback.Failed
			status.Failure = p.failure
		}
		return nil
	})
	return status, e
}
func (p *Paper) Close() error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	select {
	case p.gate <- struct{}{}:
	case <-ctx.Done():
		return translate(ctx.Err())
	}
	defer func() { <-p.gate }()
	if !p.closed {
		p.closed = true
		if p.active != nil {
			p.closeErr = p.active.Close()
		}
		p.active = nil
	}
	return p.closeErr
}
