// SPDX-FileCopyrightText: 2026 dot-1245
// SPDX-License-Identifier: AGPL-3.0-or-later

package plugin

import (
	"context"
	"errors"

	"github.com/dfmpd/dfmpd-playback-mpv/internal/playback"
	sdk "github.com/dfmpd/dfmpd-sdk/playback"
)

// NewBackend converts plugin-local adapter values at the SDK boundary.
func NewBackend(a playback.Adapter) sdk.Backend { return &backend{a} }

type backend struct{ adapter playback.Adapter }

func toSDKError(err error) error {
	var e *playback.Error
	if errors.As(err, &e) {
		return &sdk.Error{Code: sdk.Code(e.Code), Message: e.Message}
	}
	return err
}
func (b *backend) Play(ctx context.Context, input sdk.Input) error {
	return toSDKError(b.adapter.Play(ctx, playback.Input{Location: input.Location, Kind: input.Kind}))
}
func (b *backend) PlayPaused(ctx context.Context, input sdk.Input) error {
	v, ok := b.adapter.(playback.PausedAdapter)
	if !ok {
		return &sdk.Error{Code: sdk.Rejected, Message: "paused loading unsupported"}
	}
	return toSDKError(v.PlayPaused(ctx, playback.Input{Location: input.Location, Kind: input.Kind}))
}
func (b *backend) Pause(ctx context.Context) error  { return toSDKError(b.adapter.Pause(ctx)) }
func (b *backend) Resume(ctx context.Context) error { return toSDKError(b.adapter.Resume(ctx)) }
func (b *backend) Stop(ctx context.Context) error   { return toSDKError(b.adapter.Stop(ctx)) }
func (b *backend) Seek(ctx context.Context, seconds float64) error {
	return toSDKError(b.adapter.Seek(ctx, seconds))
}
func (b *backend) Status(ctx context.Context) (sdk.Status, error) {
	s, err := b.adapter.Status(ctx)
	var failure *sdk.Error
	if s.Failure != nil {
		failure = &sdk.Error{Code: sdk.Code(s.Failure.Code), Message: s.Failure.Message}
	}
	return sdk.Status{Duration: s.Duration, Volume: s.Volume, EndReason: s.EndReason, State: sdk.State(s.State), Idle: s.Idle, Paused: s.Paused, Position: s.Position, Failure: failure}, toSDKError(err)
}
func (b *backend) Close() error { return toSDKError(b.adapter.Close()) }

func (b *backend) SupportedInputs() []string { return []string{"local-file", "http"} }
func (b *backend) SetVolume(ctx context.Context, percent float64) error {
	v, ok := b.adapter.(playback.VolumeAdapter)
	if !ok {
		return &sdk.Error{Code: sdk.Rejected, Message: "volume unsupported"}
	}
	return toSDKError(v.SetVolume(ctx, percent))
}
