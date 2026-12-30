// SPDX-FileCopyrightText: 2026 dot-1245
// SPDX-License-Identifier: AGPL-3.0-or-later

// dfmpd-playback-mpv is an experimental stdio Playback plugin host.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/dfmpd/dfmpd-playback-mpv/internal/playback"
	"github.com/dfmpd/dfmpd-playback-mpv/internal/playback/mpv"
	"github.com/dfmpd/dfmpd-playback-mpv/internal/playback/plugin"
	sdk "github.com/dfmpd/dfmpd-sdk/playback"
)

func main() {
	executable := flag.String("mpv", "mpv", "mpv executable")
	engine := flag.String("backend", "mpv", "mpv or mpvpaper")
	paper := flag.String("mpvpaper", "mpvpaper", "mpvpaper executable")
	output := flag.String("output", "", "mpvpaper Wayland output (required for mpvpaper)")
	video := flag.Bool("video", false, "enable the mpv video window")
	flag.Parse()
	if flag.NArg() != 0 || (*engine != "mpv" && *engine != "mpvpaper") || (*engine == "mpvpaper" && *output == "") || (*engine == "mpv" && *output != "") {
		fmt.Fprintln(os.Stderr, "usage: dfmpd-playback-mpv [-backend mpv|mpvpaper] [-mpv executable] [-video] [-mpvpaper executable -output NAME]")
		os.Exit(2)
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	err := sdk.Serve(ctx, os.Stdin, os.Stdout, "dfmpd-playback-mpv", func(ctx context.Context) (sdk.Backend, error) {
		var adapter playback.Adapter
		var err error
		if *engine == "mpvpaper" {
			adapter, err = mpv.OpenPaper(*paper, *output)
		} else if *video {
			adapter, err = mpv.OpenVideo(ctx, *executable)
		} else {
			adapter, err = mpv.Open(ctx, *executable)
		}
		if err != nil {
			return nil, err
		}
		return plugin.NewBackend(adapter), nil
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
