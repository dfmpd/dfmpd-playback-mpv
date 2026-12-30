// SPDX-FileCopyrightText: 2026 dot-1245
// SPDX-License-Identifier: AGPL-3.0-or-later

package mpv

import (
	"errors"
	"strconv"
	"strings"
)

type launch struct {
	executable string
	video      bool
	paper      bool
	output     string
	initial    string
	paused     bool
	volume     float64
}

func (l launch) args(socket string) ([]string, error) {
	if !l.paper {
		video := "no"
		if l.video {
			video = "auto"
		}
		return []string{"--no-config", "--idle=yes", "--vid=" + video, "--audio-display=no", "--tls-verify=yes", "--ytdl=no", "--input-terminal=no", "--input-ipc-server=" + socket}, nil
	}
	if l.output == "" || l.initial == "" || strings.ContainsAny(socket, "\r\n\x00") || strings.ContainsAny(l.output, "\r\n\x00") {
		return nil, errors.New("invalid wallpaper launch")
	}
	// mpvpaper consumes a libmpv configuration string, not argv. Quote the private
	// socket path as a config value; no shell or user-supplied option string runs.
	paused := "no"
	if l.paused {
		paused = "yes"
	}
	options := []string{"config=no", "tls-verify=yes", "ytdl=no", "input-terminal=no", "loop-file=no", "loop-playlist=no", "pause=" + paused, "volume=" + strconv.FormatFloat(l.volume, 'f', -1, 64), "input-ipc-server=" + strconv.Quote(socket)}
	return []string{"-o", strings.Join(options, " "), "--", l.output, l.initial}, nil
}
