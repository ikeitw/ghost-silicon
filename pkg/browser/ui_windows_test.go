package browser

import (
	"strings"
	"testing"
)

func TestInternalPageAssets(t *testing.T) {
	panel := &WebViewPanel{}
	for _, name := range []string{"newtab", "privacy", "bookmarks", "history", "downloads", "profiles", "settings", "network", "audit"} {
		raw := "ghost://" + name
		html := panel.ghostPageHTML(raw)
		if tabURL(raw) != raw || !strings.Contains(html, "<title>"+raw+"</title>") || strings.Contains(html, "{{") {
			t.Errorf("incomplete page %s", raw)
		}
	}
	if strings.Contains(setupPageHTML(nil), "{{") {
		t.Error("unresolved setup placeholder")
	}
	if strings.Count(toolbarHTML, "GS_SEARCH_URL") != 1 {
		t.Error("missing toolbar search URL placeholder")
	}
}
