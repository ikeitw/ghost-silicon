package browser

import (
	"encoding/json"
	"strings"

	"ghost-silicon/pkg/identity"
)

type privacyData struct {
	ProfileName         string  `json:"profileName"`
	BlockedCount        int64   `json:"blockedCount"`
	UserAgent           string  `json:"userAgent"`
	Platform            string  `json:"platform"`
	Language            string  `json:"language"`
	Timezone            string  `json:"timezone"`
	HardwareConcurrency int     `json:"hardwareConcurrency"`
	DeviceMemory        float64 `json:"deviceMemory"`
	GPUVendor           string  `json:"gpuVendor"`
	GPURenderer         string  `json:"gpuRenderer"`
	CanvasSeed          int64   `json:"canvasSeed"`
	AudioSeed           int64   `json:"audioSeed"`
	WebGLSeed           int64   `json:"webglSeed"`
}

type profileDataFull struct {
	ProfileName         string   `json:"profileName"`
	UserAgent           string   `json:"userAgent"`
	Platform            string   `json:"platform"`
	Language            string   `json:"language"`
	Languages           []string `json:"languages"`
	Timezone            string   `json:"timezone"`
	HardwareConcurrency int      `json:"hardwareConcurrency"`
	DeviceMemory        float64  `json:"deviceMemory"`
	GPUVendor           string   `json:"gpuVendor"`
	GPURenderer         string   `json:"gpuRenderer"`
	CanvasSeed          int64    `json:"canvasSeed"`
	AudioSeed           int64    `json:"audioSeed"`
	WebGLSeed           int64    `json:"webglSeed"`
	FontSeed            int64    `json:"fontSeed"`
}

type profileListItem struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	OS      string `json:"os"`
	Browser string `json:"browser"`
	Active  bool   `json:"active"`
}

func (p *WebViewPanel) bindProfile(wv *browserView) {
	wv.bindInternal("__ghostGetPrivacyData", func() string {
		cfg := p.buildConfig()
		prof := p.br.Profile()
		d := privacyData{
			ProfileName: prof.Name, BlockedCount: p.blocker.BlockedCount(),
			UserAgent: cfg.UserAgent, Platform: cfg.Platform, Language: cfg.Language,
			Timezone: cfg.Timezone, HardwareConcurrency: cfg.HardwareConcurrency,
			DeviceMemory: cfg.DeviceMemory, GPUVendor: cfg.GPUVendor,
			GPURenderer: cfg.GPURenderer, CanvasSeed: cfg.CanvasSeed,
			AudioSeed: cfg.AudioSeed, WebGLSeed: cfg.WebGLSeed,
		}
		b, _ := json.Marshal(d)
		return string(b)
	})
	wv.bindInternal("__ghostGetProfile", func() string {
		cfg := p.buildConfig()
		prof := p.br.Profile()
		d := profileDataFull{
			ProfileName: prof.Name, UserAgent: cfg.UserAgent, Platform: cfg.Platform,
			Language: cfg.Language, Languages: cfg.Languages, Timezone: cfg.Timezone,
			HardwareConcurrency: cfg.HardwareConcurrency, DeviceMemory: cfg.DeviceMemory,
			GPUVendor: cfg.GPUVendor, GPURenderer: cfg.GPURenderer,
			CanvasSeed: cfg.CanvasSeed, AudioSeed: cfg.AudioSeed,
			WebGLSeed: cfg.WebGLSeed, FontSeed: cfg.FontSeed,
		}
		b, _ := json.Marshal(d)
		return string(b)
	})
	wv.bindInternal("__ghostSaveProfile", func(jsonStr string) bool {
		var cfg profileDataFull
		if err := json.Unmarshal([]byte(jsonStr), &cfg); err != nil {
			return false
		}
		prof := *p.br.Profile()
		prof.Browser.UserAgent = cfg.UserAgent
		prof.Hardware.Platform = cfg.Platform
		prof.Network.Timezone = cfg.Timezone
		if cfg.HardwareConcurrency > 0 {
			prof.Hardware.CPUCores = cfg.HardwareConcurrency
		}
		if cfg.DeviceMemory > 0 {
			prof.Hardware.RAMMb = int(cfg.DeviceMemory * 1024)
		}
		if cfg.Language != "" {
			prof.Browser.Languages = []string{cfg.Language}
		}
		p.br.UpdateProfile(&prof)
		p.auditLog.record("settings-save", "profile settings updated for "+prof.Name)
		if err := p.injectPolyfill(); err != nil {
			p.log.Warn("polyfill re-injection after settings save failed", "error", err.Error())
		}
		return true
	})
	wv.bindInternal("__ghostListProfiles", func() string {
		activeID := p.br.Profile().ID
		var items []profileListItem
		if p.identityStore != nil {
			if metas, err := p.identityStore.List(); err == nil {
				for _, m := range metas {
					item := profileListItem{ID: m.ID, Name: m.Name, Active: m.ID == activeID}
					if full, err2 := p.identityStore.Load(m.ID); err2 == nil {
						item.OS = full.Hardware.Platform
						item.Browser = extractBrowserName(full.Browser.UserAgent)
					}
					items = append(items, item)
				}
			}
		}
		if len(items) == 0 {
			prof := p.br.Profile()
			items = []profileListItem{{
				ID: prof.ID, Name: prof.Name,
				OS: prof.Hardware.Platform, Browser: extractBrowserName(prof.Browser.UserAgent),
				Active: true,
			}}
		}
		b, _ := json.Marshal(items)
		return string(b)
	})
	wv.bindInternal("__ghostSwitchProfile", func(id string) bool {
		if p.identityStore == nil {
			return false
		}
		newProf, err := p.identityStore.Load(id)
		if err != nil {
			p.log.Warn("switch profile: load failed", "id", id, "error", err.Error())
			return false
		}
		p.br.UpdateProfile(newProf)
		if p.rotState != nil {
			if rs, e2 := identity.NewRotationState(newProf, p.rotPolicy); e2 == nil {
				p.rotState = rs
			}
		}
		if err2 := p.injectPolyfill(); err2 != nil {
			p.log.Warn("polyfill re-injection after profile switch failed", "error", err2.Error())
		}
		p.auditLog.record("profile-switch", "switched to "+newProf.Name)
		p.log.Info("profile switched", "id", id, "name", newProf.Name)
		return true
	})
}

func extractBrowserName(ua string) string {
	switch {
	case strings.Contains(ua, "Chrome"):
		return "Chrome"
	case strings.Contains(ua, "Firefox"):
		return "Firefox"
	case strings.Contains(ua, "Safari"):
		return "Safari"
	default:
		return "Browser"
	}
}
