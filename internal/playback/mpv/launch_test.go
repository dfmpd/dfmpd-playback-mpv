// SPDX-FileCopyrightText: 2026 dot-1245
// SPDX-License-Identifier: AGPL-3.0-or-later

package mpv

import (
	"context"
	"os/exec"
	"reflect"
	"strings"
	"testing"

	"github.com/dfmpd/dfmpd-playback-mpv/internal/playback"
)

func TestWallpaperLaunchPreservesLiteralValues(t *testing.T) {
	args, e := (launch{paper: true, output: "DP-1 DP-2", initial: "https://example.invalid/video?a=b&c=d", paused: true, volume: 25}).args("/tmp/private directory/ipc")
	if e != nil {
		t.Fatal(e)
	}
	if !reflect.DeepEqual(args[2:], []string{"--", "DP-1 DP-2", "https://example.invalid/video?a=b&c=d"}) {
		t.Fatal("argv values split", args)
	}
	for _, required := range []string{`input-ipc-server="/tmp/private directory/ipc"`, "tls-verify=yes", "pause=yes", "ytdl=no"} {
		if !strings.Contains(args[1], required) {
			t.Fatal("missing option", required)
		}
	}
	for _, forbidden := range []string{"auto-stop", "auto-pause", "loop-file=yes", "--fork"} {
		if strings.Contains(strings.Join(args, " "), forbidden) {
			t.Fatal("unowned lifecycle option")
		}
	}
}

func TestWallpaperIdleDoesNotStartEngine(t *testing.T) {
	executable, e := exec.LookPath("true")
	if e != nil {
		t.Skip("true unavailable")
	}
	p, e := OpenPaper(executable, "DP-1")
	if e != nil {
		t.Fatal(e)
	}
	defer p.Close()
	if e := p.SetVolume(context.Background(), 20); e != nil {
		t.Fatal(e)
	}
	s, e := p.Status(context.Background())
	if e != nil || !s.Idle || p.active != nil || s.Volume == nil || *s.Volume != 20 {
		t.Fatal(s, e)
	}
	if e := p.Stop(context.Background()); e != nil {
		t.Fatal(e)
	}
	if e := p.Resume(context.Background()); e != nil {
		t.Fatal(e)
	}
	if p.active != nil {
		t.Fatal("Resume started wallpaper after Stop")
	}
	if e := p.Seek(context.Background(), 1); e == nil {
		t.Fatal("idle seek accepted")
	}
	if e := p.Play(context.Background(), playback.Input{Location: "/nonexistent/video"}); e == nil {
		t.Fatal("missing file accepted")
	}
}
