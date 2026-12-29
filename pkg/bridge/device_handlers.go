package bridge

import (
	"context"

	"ghost-silicon/internal/ipc/messages"
)

// ── hardware handlers ────────────────────────────────────────────────────────

func (b *Bridge) handleGetCPUCores(_ context.Context) (any, error) {
	profile := b.requestProfile(messages.MethodHardwareGetCPUCores)
	return &messages.HardwareCPUCoresResponse{
		Cores: profile.Hardware.CPUCores,
	}, nil
}

func (b *Bridge) handleGetRAM(_ context.Context) (any, error) {
	profile := b.requestProfile(messages.MethodHardwareGetRAM)
	return &messages.HardwareRAMResponse{
		DeviceMemoryGB: profile.Hardware.DeviceMemoryGB(),
	}, nil
}

func (b *Bridge) handleGetGPU(_ context.Context) (any, error) {
	profile := b.requestProfile(messages.MethodHardwareGetGPU)
	return &messages.HardwareGPUResponse{
		Vendor:   profile.Hardware.GPUVendor,
		Renderer: profile.Hardware.GPURenderer,
	}, nil
}

// ── navigator handler ────────────────────────────────────────────────────────

func (b *Bridge) handleGetNavigator(_ context.Context) (any, error) {
	profile := b.requestProfile(messages.MethodNavigatorGetProfile)
	br := &profile.Browser
	return &messages.NavigatorProfileResponse{
		UserAgent:      br.UserAgent,
		AppVersion:     br.AppVersion,
		Vendor:         br.Vendor,
		VendorSub:      br.VendorSub,
		Product:        br.Product,
		ProductSub:     br.ProductSub,
		Languages:      br.Languages,
		DoNotTrack:     br.DoNotTrack,
		CookieEnabled:  br.CookieEnabled,
		MaxTouchPoints: profile.Hardware.MaxTouchPoints,
		Platform:       profile.Hardware.Platform,
	}, nil
}

// ── screen handler ───────────────────────────────────────────────────────────

func (b *Bridge) handleGetScreen(_ context.Context) (any, error) {
	profile := b.requestProfile(messages.MethodScreenGetProfile)
	s := &profile.Screen
	return &messages.ScreenProfileResponse{
		Width:            s.Width,
		Height:           s.Height,
		AvailWidth:       s.AvailWidth,
		AvailHeight:      s.AvailHeight,
		ColorDepth:       s.ColorDepth,
		PixelDepth:       s.PixelDepth,
		DevicePixelRatio: s.DevicePixelRatio,
		Orientation:      string(s.Orientation),
	}, nil
}

// ── noise handlers ───────────────────────────────────────────────────────────

func (b *Bridge) handleGetCanvasSeed(_ context.Context) (any, error) {
	return &messages.NoiseSeedResponse{Seed: b.Profile().Noise.CanvasSeed}, nil
}
func (b *Bridge) handleGetAudioSeed(_ context.Context) (any, error) {
	return &messages.NoiseSeedResponse{Seed: b.Profile().Noise.AudioSeed}, nil
}
func (b *Bridge) handleGetWebGLSeed(_ context.Context) (any, error) {
	return &messages.NoiseSeedResponse{Seed: b.Profile().Noise.WebGLSeed}, nil
}
func (b *Bridge) handleGetFontSeed(_ context.Context) (any, error) {
	return &messages.NoiseSeedResponse{Seed: b.Profile().Noise.FontSeed}, nil
}
