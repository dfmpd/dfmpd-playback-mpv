<!-- SPDX-License-Identifier: AGPL-3.0-or-later -->

# dfmpd-playback-mpv

Independent experimental Playback plugin for DFMPD. Plugin ID (the protocol's
capability `name`) and executable name are both `dfmpd-playback-mpv`.
It controls a child mpv process through mpv JSON IPC; its host connection is the
separate DFMPD SDK stdio protocol. It owns no queue, Source, or client IPC.

## Requirements and build

- Go 1.27.2 or later, as specified by go.mod.
- Linux for the currently tested DFMPD process-group supervision, and Unix sockets.
- mpv 0.41.0 and 0.42.0 have been verified. Older versions have not been qualified;
  there is no claim of a lower supported minimum or runtime version gate.
  mpv must support `--input-ipc-server`, `loadfile`, `seek absolute+exact`,
  idle/pause/time-pos properties, and file-loaded/end-file events.
- mpv must include the codecs/output backend required by your media and system.
  FLAC and MP3 decoding belong to mpv, not this plugin.
- The sole Go module dependency is `github.com/dfmpd/dfmpd-sdk`. New optional
  Playback features currently use a development replace to `../SDK` pending publication.
  No daemon source or go.work is required. FFmpeg is only needed by host media tests.

```sh
GOWORK=off go mod tidy
GOWORK=off go test ./...
GOWORK=off go test -race ./...
GOWORK=off go vet ./...
GOWORK=off go build ./...
GOWORK=off go build -o ./dfmpd-playback-mpv ./cmd/dfmpd-playback-mpv
```

Tests use fake IPC peers plus real mpv with generated WAV/null output. Real mpv
cases skip when mpv is absent. The internal adapter and tests were copied from
DFMPD for C2; its local types are converted to SDK types only at the plugin
boundary in `internal/playback/plugin`.

## Run with DFMPD

Build/install the daemon separately, then provide the explicit plugin path:

```sh
dfmpd -playback-plugin /absolute/path/dfmpd-playback-mpv
# Optional mpv executable override (forwarded to the plugin in C2):
dfmpd -playback-plugin /absolute/path/dfmpd-playback-mpv -playback-plugin-arg=-mpv -playback-plugin-arg=/usr/bin/mpv
```

The daemon requires a private `XDG_RUNTIME_DIR`. Use `dfmpc` separately for
queue add/play, next/previous, pause/resume, seek, stop, and status.
The plugin also accepts `-mpv executable` directly, but it is not an interactive
player: stdin/stdout are reserved for newline-delimited JSON-RPC, stderr for
logs. The host must initialize the session and supervise the process.

Protocol version 1 declares kind `playback`, inputs `local-file`/`http`, and operations
play/pause/resume/stop/seek/status plus optional volume. The SDK handles `plugin.initialize` and
`plugin.shutdown`, framing, required-field validation and deadlines. Unknown
JSON fields are allowed within the supported version. Public DFMPD client IPC
and raw mpv replies are not exposed through this boundary.

## Limits and cleanup

Local inputs must be accessible regular files. Typed HTTP/HTTPS inputs are also accepted;
TLS verification is enabled and raw engine diagnostics are suppressed to avoid URL leaks.
The daemon normally supplies an opaque loopback relay URL, keeping provider authentication
and system-CA upstream fetching outside mpv. There is no automatic discovery, installation, restart, or hot reload. A successful
play acknowledges acceptance, not audible playback. Timeouts/lost replies can
leave an operation outcome unknown; mutations must not be automatically retried.
The SDK protocol remains experimental, not a stable general plugin API.

The plugin normally closes/reaps mpv and removes its private socket directory on
shutdown, EOF, or SIGINT/SIGTERM. SIGKILL cannot run this cleanup. DFMPD's host-side
supervisor owns process-group TERM/KILL cleanup after plugin death/stalls; the
plugin does not create a new group or escape the host's group. The host reaps its
direct child, while init/systemd reaps orphaned mpv descendants after a plugin
crash. Daemon SIGKILL, escaped groups, unavailable signal permissions, and
uninterruptible kernel sleep remain outside bounded cleanup guarantees. A killed
plugin can leave its private socket directory behind. This is not a sandbox.

C3 removes the daemon's duplicate implementation and moves `cmd/mpv-probe` here.
Build/run the diagnostic with `go run ./cmd/mpv-probe AUDIO_FILE` (optional
`-mpv executable` before the file). Its command/output behavior is preserved.
For C3 hosts the backend override is explicit generic argument forwarding:

```sh
dfmpd -playback-plugin /absolute/path/dfmpd-playback-mpv \
 -playback-plugin-arg=-mpv -playback-plugin-arg=/usr/bin/mpv
```

The earlier daemon `-mpv` example applies only to hosts through C2.

## Host compatibility tests

From a separate DFMPD checkout, without requiring this repository's placement:

```sh
GOWORK=off DFMPD_TEST_PLAYBACK_PLUGIN=/absolute/path/dfmpd-playback-mpv \
  go test ./cmd/dfmpd ./internal/playback/plugin \
  -run 'TestRealFLACQueue|TestRealMPVFailureRecovery' -count=1 -v
```

These verify two FLAC queue entries, next/previous, pause/resume, seek/stop,
normal process/socket cleanup, SIGKILL/SIGSTOP recovery, and continued Core/Queue
availability. They use null audio, not audible output. On C3 hosts these media cases skip when the variable is absent; normal host
tests use fake SDK processes. C2 hosts retain their original in-tree default.

Repository: https://github.com/dfmpd/dfmpd-playback-mpv.
This repository is managed independently of the DFMPD daemon.
Code copied from DFMPD remains under AGPL; see the license notice below.

## Current optional v1 additions

The host checks capability `http` before sending Input.kind=http, and operation
`volume` before sending playback.volume(percent=0..100). Absent kind remains local.
Status may include duration_seconds, volume_percent and end_reason; unknown old
fields remain compatible. No mandatory method was added to the old Backend
interface. Natural end reporting supports Core's automatic queue advance.
Real Navidrome decoding through the host relay has passed with null audio output;
audible desktop output remains a manual acceptance check.

## Video and mpvpaper

The same binary supports `-video` for an ordinary mpv video window, or
`-backend mpvpaper -output OUTPUT` (optional `-mpvpaper PATH`) for a Wayland
wallpaper Playback. Default remains audio-only mpv. Select one backend per instance;
Core owns audio/video together and no second renderer is spawned for synchronization.
mpvpaper must be installed separately; a compatible Wayland compositor/output is
required (this work was tested with installed mpvpaper 1.9 and mpv 0.42.0; verify
with your local versions). No platform portability is claimed for mpvpaper.

Source resolves yt-dlp input; mpv ytdl is disabled. Video-window close stops the
current media while keeping the backend reusable. The wallpaper backend starts
lazily on Play, stops/reaps its renderer on Stop, and does not enable auto-pause,
auto-stop or independent loop modes. Existing nonempty mpvpaper pause/stop lists
are refused to avoid competing control policy; the plugin never edits them.
Shutdown, reader and process waits are bounded and cleanup failure is reported.
Optional `play_paused` loads with pause established before loadfile.

Own silent video fixtures passed real yt-dlp/Core/mpv null-rendering E2E and actual
Wayland mpvpaper rendering with null audio. This does not establish audible output,
human visual acceptance or every compositor/version combination.

## License

DFMPD-authored software in this repository is licensed under the
GNU Affero General Public License, version 3 or (at your option) any later
version (`AGPL-3.0-or-later`). See [LICENSE](LICENSE) for the version 3 text.

Third-party software and materials retain their own licenses. Running an
external program does not relicense it under this repository's license.

New standalone documentation is intended to use
[CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/) and must carry
an explicit license notice. This policy does not retroactively relicense
existing documentation; files without a separate notice retain this
repository's existing license. Source code and code examples remain under
`AGPL-3.0-or-later` unless explicitly stated otherwise.
