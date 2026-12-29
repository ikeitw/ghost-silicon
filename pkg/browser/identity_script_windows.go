package browser

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	webview2 "github.com/jchv/go-webview2"

	"ghost-silicon/pkg/identity"
)

type profileConfig struct {
	UserAgent           string   `json:"userAgent"`
	AppVersion          string   `json:"appVersion"`
	Vendor              string   `json:"vendor"`
	VendorSub           string   `json:"vendorSub"`
	Product             string   `json:"product"`
	ProductSub          string   `json:"productSub"`
	Languages           []string `json:"languages"`
	Language            string   `json:"language"`
	DoNotTrack          string   `json:"doNotTrack"`
	CookieEnabled       bool     `json:"cookieEnabled"`
	HardwareConcurrency int      `json:"hardwareConcurrency"`
	DeviceMemory        float64  `json:"deviceMemory"`
	MaxTouchPoints      int      `json:"maxTouchPoints"`
	Platform            string   `json:"platform"`
	ScreenWidth         int      `json:"screenWidth"`
	ScreenHeight        int      `json:"screenHeight"`
	ScreenAvailWidth    int      `json:"screenAvailWidth"`
	ScreenAvailHeight   int      `json:"screenAvailHeight"`
	ColorDepth          int      `json:"colorDepth"`
	PixelDepth          int      `json:"pixelDepth"`
	DevicePixelRatio    float64  `json:"devicePixelRatio"`
	CanvasSeed          int64    `json:"canvasSeed"`
	AudioSeed           int64    `json:"audioSeed"`
	WebGLSeed           int64    `json:"webglSeed"`
	FontSeed            int64    `json:"fontSeed"`
	GPUVendor           string   `json:"gpuVendor"`
	GPURenderer         string   `json:"gpuRenderer"`
	Timezone            string   `json:"timezone"`
}

func (p *WebViewPanel) buildConfig() *profileConfig {
	prof := p.br.Profile()
	hw := &prof.Hardware
	br := &prof.Browser
	sc := &prof.Screen
	no := &prof.Noise
	langs := br.Languages
	if len(langs) == 0 {
		langs = []string{"en-US", "en"}
	}
	return &profileConfig{
		UserAgent:           br.UserAgent,
		AppVersion:          br.AppVersion,
		Vendor:              br.Vendor,
		VendorSub:           br.VendorSub,
		Product:             br.Product,
		ProductSub:          br.ProductSub,
		Languages:           langs,
		Language:            br.PrimaryLanguage(),
		DoNotTrack:          br.DoNotTrack,
		CookieEnabled:       br.CookieEnabled,
		HardwareConcurrency: hw.CPUCores,
		DeviceMemory:        hw.DeviceMemoryGB(),
		MaxTouchPoints:      hw.MaxTouchPoints,
		Platform:            hw.Platform,
		ScreenWidth:         sc.Width,
		ScreenHeight:        sc.Height,
		ScreenAvailWidth:    sc.AvailWidth,
		ScreenAvailHeight:   sc.AvailHeight,
		ColorDepth:          sc.ColorDepth,
		PixelDepth:          sc.PixelDepth,
		DevicePixelRatio:    sc.DevicePixelRatio,
		CanvasSeed:          no.CanvasSeed,
		AudioSeed:           no.AudioSeed,
		WebGLSeed:           no.WebGLSeed,
		FontSeed:            no.FontSeed,
		GPUVendor:           hw.GPUVendor,
		GPURenderer:         hw.GPURenderer,
		Timezone:            prof.Network.Timezone,
	}
}

func (p *WebViewPanel) injectPolyfill() error {
	for _, page := range p.pages {
		if err := p.injectPolyfillOn(page); err != nil {
			return err
		}
	}
	return nil
}

func (p *WebViewPanel) injectPolyfillOn(wv webview2.WebView) error {
	cfg := p.buildConfig()
	cfgJSON, err := json.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("marshal profile config: %w", err)
	}
	wv.Init(strings.Replace(identityScript, "GS_PROFILE_JSON", string(cfgJSON), 1))
	p.log.Info("polyfill injected", "profile_id", p.br.Profile().ID)
	return nil
}

// Look up the current state on the UI thread, since a profile switch
// replaces it. Only one check can be queued at a time.
func (p *WebViewPanel) scheduleRotation() {
	if p.shuttingDown || p.rotState == nil || p.rotPolicy.Trigger != identity.RotationOnInterval {
		return
	}
	p.rotationTimer = time.AfterFunc(10*time.Second, func() {
		p.mainWindow.Synchronize(func() {
			if p.shuttingDown || p.rotState == nil {
				return
			}
			if prof, rotated := p.rotState.CheckInterval(); rotated {
				p.applyRotation(p.rotState, prof, "interval")
			}
			p.scheduleRotation()
		})
	})
}

func (p *WebViewPanel) applyRotation(state *identity.RotationState, prof *identity.Profile, trigger string) {
	if p.shuttingDown || state != p.rotState || state.Current() != prof {
		return
	}
	p.br.UpdateProfile(prof)
	p.UpdateProfile()
	p.auditLog.record("rotation", trigger+" rotation → "+prof.Name)
}
