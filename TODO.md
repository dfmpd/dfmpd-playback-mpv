# mpv Playback progress

- [x] Independent mpv process adapter, stdio Playback v1, local probe.
- [x] Capability-declared HTTP inputs and volume commands, preserving local-file operations.
- [x] Publish duration/volume/end reason for observed state and natural queue advance.
- [x] Enable TLS verification for direct HTTP inputs and suppress URL-bearing engine diagnostics.
- [x] Verify real Navidrome audio decoding through the host's private TLS-validating relay (null audio output).
- [x] Replace local SDK dependency after publication. (SDK公開済み。利用側の依存固定・独立検証も完了。)
- [ ] Windows/macOS transport/process behavior remains future work.

## Daily-use Playback

- [x] Capability-based play_paused with pause-before-load test.
- [x] Explicit ordinary video mode and alternative mpvpaper backend.
- [x] Lazy wallpaper process lifecycle, no independent control policy.
- [x] Bounded process/reader cleanup and reusable close-window behavior.
- [x] Actual Wayland mpvpaper renderer E2E (silent fixture, null audio).
- [ ] Audible output and desktop session/output loss acceptance across supported environments.

## 公開SDK依存と文書再編（2026-12-30）

- [x] SDK `v0.0.0-20261230133754-df96cfdf902a` の公開を確認。利用側6モジュールからローカルreplaceを除去。
- [x] 隣接SDKなしの各利用側一時コピーでtest・race・vet・buildを確認。
- [x] 利用側の依存固定と人向け文書の再編を完了。
- 人向け文書はWebsiteで目的別に再編。厳密な型・通信契約と過去の検証記録は各リポジトリへ残す。
