package browser

type setupOSPreset struct {
	Label    string
	Platform string
	CPUCores int
	RAMMb    int
	Width    int
	Height   int
}

type setupGPUPreset struct {
	Label    string
	Vendor   string
	Renderer string
}

type setupBrowserPreset struct {
	Label         string
	UAWindows     string // UA for Windows OS presets
	UAMac         string // UA for macOS OS presets
	UALinux       string // UA for Linux OS presets
	AppVerWindows string
	AppVerMac     string
	AppVerLinux   string
	Vendor        string
	ProductSub    string
	// DefaultSearch is the URL prefix used when text is typed in the address bar.
	DefaultSearch string
}

var wizardOSPresets = []setupOSPreset{
	{"Windows 11 Desktop  (1920×1080, 8-core, 16 GB)", "Win32", 8, 16384, 1920, 1080},
	{"Windows 11 Laptop   (1366×768,  4-core,  8 GB)", "Win32", 4, 8192, 1366, 768},
	{"Windows 11 Gaming   (2560×1440, 16-core, 32 GB)", "Win32", 16, 32768, 2560, 1440},
	{"Windows 10 Desktop  (1920×1080,  8-core, 16 GB)", "Win32", 8, 16384, 1920, 1080},
	{"macOS (spoofed)     (1920×1080,  8-core, 16 GB)", "MacIntel", 8, 16384, 1920, 1080},
	{"Linux (spoofed)     (1920×1080,  4-core,  8 GB)", "Linux x86_64", 4, 8192, 1920, 1080},
}

var wizardGPUPresets = []setupGPUPreset{
	{"NVIDIA GeForce RTX 4070", "Google Inc. (NVIDIA)", "ANGLE (NVIDIA, NVIDIA GeForce RTX 4070 Direct3D11 vs_5_0 ps_5_0, D3D11)"},
	{"NVIDIA GeForce RTX 3060", "Google Inc. (NVIDIA)", "ANGLE (NVIDIA, NVIDIA GeForce RTX 3060 Direct3D11 vs_5_0 ps_5_0, D3D11)"},
	{"NVIDIA GeForce GTX 1660 Ti", "Google Inc. (NVIDIA)", "ANGLE (NVIDIA, NVIDIA GeForce GTX 1660 Ti Direct3D11 vs_5_0 ps_5_0, D3D11)"},
	{"NVIDIA GeForce RTX 2060", "Google Inc. (NVIDIA)", "ANGLE (NVIDIA, NVIDIA GeForce RTX 2060 Direct3D11 vs_5_0 ps_5_0, D3D11)"},
	{"AMD Radeon RX 7600", "Google Inc. (AMD)", "ANGLE (AMD, AMD Radeon RX 7600 Direct3D11 vs_5_0 ps_5_0, D3D11)"},
	{"AMD Radeon RX 6700 XT", "Google Inc. (AMD)", "ANGLE (AMD, AMD Radeon RX 6700 XT Direct3D11 vs_5_0 ps_5_0, D3D11)"},
	{"AMD Radeon RX 5700 XT", "Google Inc. (AMD)", "ANGLE (AMD, AMD Radeon RX 5700 XT Direct3D11 vs_5_0 ps_5_0, D3D11)"},
	{"Intel UHD Graphics 630", "Google Inc. (Intel)", "ANGLE (Intel, Intel(R) UHD Graphics 630 Direct3D11 vs_5_0 ps_5_0, D3D11)"},
	{"Intel UHD Graphics 620", "Google Inc. (Intel)", "ANGLE (Intel, Intel(R) UHD Graphics 620 Direct3D11 vs_5_0 ps_5_0, D3D11)"},
	{"Intel Iris Xe Graphics", "Google Inc. (Intel)", "ANGLE (Intel, Intel(R) Iris(R) Xe Graphics Direct3D11 vs_5_0 ps_5_0, D3D11)"},
	{"AMD Radeon 680M (laptop)", "Google Inc. (AMD)", "ANGLE (AMD, AMD Radeon(TM) 680M Direct3D11 vs_5_0 ps_5_0, D3D11)"},
}

var wizardBrowserPresets = []setupBrowserPreset{
	{
		Label:         "Google Chrome 125",
		UAWindows:     "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/125.0.0.0 Safari/537.36",
		UAMac:         "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/125.0.0.0 Safari/537.36",
		UALinux:       "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/125.0.0.0 Safari/537.36",
		AppVerWindows: "5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/125.0.0.0 Safari/537.36",
		AppVerMac:     "5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/125.0.0.0 Safari/537.36",
		AppVerLinux:   "5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/125.0.0.0 Safari/537.36",
		Vendor:        "Google Inc.", ProductSub: "20030107",
		DefaultSearch: "https://www.google.com/search?q=",
	},
	{
		Label:         "Microsoft Edge 125",
		UAWindows:     "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/125.0.0.0 Safari/537.36 Edg/125.0.0.0",
		UAMac:         "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/125.0.0.0 Safari/537.36 Edg/125.0.0.0",
		UALinux:       "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/125.0.0.0 Safari/537.36 Edg/125.0.0.0",
		AppVerWindows: "5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/125.0.0.0 Safari/537.36 Edg/125.0.0.0",
		AppVerMac:     "5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/125.0.0.0 Safari/537.36 Edg/125.0.0.0",
		AppVerLinux:   "5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/125.0.0.0 Safari/537.36 Edg/125.0.0.0",
		Vendor:        "Google Inc.", ProductSub: "20030107",
		DefaultSearch: "https://www.bing.com/search?q=",
	},
	{
		Label:         "Brave 1.66",
		UAWindows:     "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/125.0.0.0 Safari/537.36",
		UAMac:         "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/125.0.0.0 Safari/537.36",
		UALinux:       "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/125.0.0.0 Safari/537.36",
		AppVerWindows: "5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/125.0.0.0 Safari/537.36",
		AppVerMac:     "5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/125.0.0.0 Safari/537.36",
		AppVerLinux:   "5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/125.0.0.0 Safari/537.36",
		Vendor:        "", ProductSub: "20030107",
		DefaultSearch: "https://duckduckgo.com/?q=",
	},
	{
		Label:         "Mozilla Firefox 126",
		UAWindows:     "Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:126.0) Gecko/20100101 Firefox/126.0",
		UAMac:         "Mozilla/5.0 (Macintosh; Intel Mac OS X 10.15; rv:126.0) Gecko/20100101 Firefox/126.0",
		UALinux:       "Mozilla/5.0 (X11; Linux x86_64; rv:126.0) Gecko/20100101 Firefox/126.0",
		AppVerWindows: "5.0 (Windows NT 10.0; Win64; x64; rv:126.0) Gecko/20100101 Firefox/126.0",
		AppVerMac:     "5.0 (Macintosh; Intel Mac OS X 10.15; rv:126.0) Gecko/20100101 Firefox/126.0",
		AppVerLinux:   "5.0 (X11; Linux x86_64; rv:126.0) Gecko/20100101 Firefox/126.0",
		Vendor:        "", ProductSub: "",
		DefaultSearch: "https://www.google.com/search?q=",
	},
	{
		Label:         "DuckDuckGo Browser",
		UAWindows:     "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/125.0.0.0 Safari/537.36",
		UAMac:         "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/125.0.0.0 Safari/537.36",
		UALinux:       "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/125.0.0.0 Safari/537.36",
		AppVerWindows: "5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/125.0.0.0 Safari/537.36",
		AppVerMac:     "5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/125.0.0.0 Safari/537.36",
		AppVerLinux:   "5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/125.0.0.0 Safari/537.36",
		Vendor:        "", ProductSub: "20030107",
		DefaultSearch: "https://duckduckgo.com/?q=",
	},
	{
		Label:         "Yandex Browser 24.4",
		UAWindows:     "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.6367.82 YaBrowser/24.4.2.985 Yowser/2.5 Safari/537.36",
		UAMac:         "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.6367.82 YaBrowser/24.4.2.985 Yowser/2.5 Safari/537.36",
		UALinux:       "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.6367.82 YaBrowser/24.4.2.985 Yowser/2.5 Safari/537.36",
		AppVerWindows: "5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.6367.82 YaBrowser/24.4.2.985 Yowser/2.5 Safari/537.36",
		AppVerMac:     "5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.6367.82 YaBrowser/24.4.2.985 Yowser/2.5 Safari/537.36",
		AppVerLinux:   "5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.6367.82 YaBrowser/24.4.2.985 Yowser/2.5 Safari/537.36",
		Vendor:        "Google Inc.", ProductSub: "20030107",
		DefaultSearch: "https://yandex.ru/search/?text=",
	},
	{
		Label:         "Opera 109",
		UAWindows:     "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/125.0.0.0 Safari/537.36 OPR/109.0.0.0",
		UAMac:         "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/125.0.0.0 Safari/537.36 OPR/109.0.0.0",
		UALinux:       "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/125.0.0.0 Safari/537.36 OPR/109.0.0.0",
		AppVerWindows: "5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/125.0.0.0 Safari/537.36 OPR/109.0.0.0",
		AppVerMac:     "5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/125.0.0.0 Safari/537.36 OPR/109.0.0.0",
		AppVerLinux:   "5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/125.0.0.0 Safari/537.36 OPR/109.0.0.0",
		Vendor:        "Google Inc.", ProductSub: "20030107",
		DefaultSearch: "https://www.google.com/search?q=",
	},
	{
		Label:         "Safari 17 (macOS spoof)",
		UAWindows:     "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.0 Safari/605.1.15",
		UAMac:         "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.0 Safari/605.1.15",
		UALinux:       "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.0 Safari/605.1.15",
		AppVerWindows: "5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.0 Safari/605.1.15",
		AppVerMac:     "5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.0 Safari/605.1.15",
		AppVerLinux:   "5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.0 Safari/605.1.15",
		Vendor:        "Apple Computer, Inc.", ProductSub: "20030107",
		DefaultSearch: "https://www.google.com/search?q=",
	},
}
