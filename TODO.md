# mpv Playback progress

- [x] Independent mpv process adapter, stdio Playback v1, local probe.
- [x] Capability-declared HTTP inputs and volume commands, preserving local-file operations.
- [x] Publish duration/volume/end reason for observed state and natural queue advance.
- [x] Enable TLS verification for direct HTTP inputs and suppress URL-bearing engine diagnostics.
- [x] Verify real Navidrome audio decoding through the host's private TLS-validating relay (null audio output).
- [ ] Replace local SDK dependency after publication.
- [ ] Windows/macOS transport/process behavior remains future work.

## Daily-use Playback

- [x] Capability-based play_paused with pause-before-load test.
- [x] Explicit ordinary video mode and alternative mpvpaper backend.
- [x] Lazy wallpaper process lifecycle, no independent control policy.
- [x] Bounded process/reader cleanup and reusable close-window behavior.
- [x] Actual Wayland mpvpaper renderer E2E (silent fixture, null audio).
- [ ] Audible output and desktop session/output loss acceptance across supported environments.
