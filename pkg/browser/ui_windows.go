package browser

import (
	"embed"
	"strconv"
	"strings"
)

// The browser ships as a single executable. Each internal page supplies a
// stylesheet and body for the common layout. New Tab has its own layout.
//
//go:embed ui/pages/*.html ui/pages/*.css
var pages embed.FS

//go:embed ui/pages/layout.html
var pageLayout string

//go:embed ui/toolbar.html
var toolbarHTML string

//go:embed ui/newtab.html
var newTabHTML string

//go:embed ui/setup.html
var setupPageTemplate string

// Only known page names can reach the embedded filesystem.
func internalPage(name string) bool {
	switch name {
	case "newtab", "privacy", "bookmarks", "history", "downloads", "profiles", "settings", "network", "audit":
		return true
	}
	return false
}

func (p *WebViewPanel) ghostPageHTML(raw string) string {
	name := strings.TrimPrefix(raw, "ghost://")
	if name == "newtab" || !internalPage(name) {
		return newTabHTML
	}
	css, cssErr := pages.ReadFile("ui/pages/" + name + ".css")
	body, bodyErr := pages.ReadFile("ui/pages/" + name + ".html")
	if cssErr != nil || bodyErr != nil {
		return newTabHTML
	}
	content := strings.ReplaceAll(strings.TrimSuffix(string(body), "\n"), "{{LOG_CAP}}", strconv.Itoa(netLogCap))
	return strings.NewReplacer("{{PAGE}}", name, "{{CSS}}", strings.TrimSuffix(string(css), "\n"), "{{BODY}}", content).Replace(pageLayout)
}

//go:embed ui/scripts/overlay.js
var overlayScript string

//go:embed ui/scripts/resize.js
var resizeScript string

//go:embed ui/scripts/find.js
var findScript string

//go:embed ui/scripts/navigation.js
var navigationScript string

//go:embed ui/scripts/identity.js
var identityScript string

//go:embed ui/scripts/bindings.js
var bindingsScript string
