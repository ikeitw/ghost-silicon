package browser

import (
	"testing"

	"github.com/lxn/win"
)

func TestTabShortcuts(t *testing.T) {
	for _, tc := range []struct {
		key              uint
		ctrl, shift, alt bool
		action           string
		id               int
	}{
		{'T', true, false, false, "new", 0},
		{'W', true, false, false, "close", 0},
		{'L', true, false, false, "address", 0},
		{'D', true, false, false, "bookmark", 0},
		{'R', true, false, false, "reload", 0},
		{win.VK_F5, false, false, false, "reload", 0},
		{win.VK_F12, false, false, false, "devtools", 0},
		{'I', true, true, false, "devtools", 0},
		{win.VK_TAB, true, false, false, "next", 0},
		{win.VK_TAB, true, true, false, "previous", 0},
		{win.VK_PRIOR, true, false, false, "previous", 0},
		{win.VK_NEXT, true, false, false, "next", 0},
		{'1', true, false, false, "number", 1},
		{'9', true, false, false, "number", 9},
		{win.VK_LEFT, false, false, true, "back", 0},
		{win.VK_RIGHT, false, false, true, "forward", 0},
		{'0', true, false, false, "", 0},
		{'W', false, false, false, "", 0},
		{'T', true, false, true, "", 0},
		{win.VK_TAB, false, true, false, "", 0},
	} {
		action, id := tabShortcut(tc.key, tc.ctrl, tc.shift, tc.alt)
		if action != tc.action || id != tc.id {
			t.Errorf("%+v: got %q, %d", tc, action, id)
		}
	}
}

func TestPendingDevToolsIntent(t *testing.T) {
	first, second := &browserView{toolsOpen: true}, &browserView{}
	p := &WebViewPanel{wv: first, devToolsPending: first}
	p.EmbedDevToolsToggle()
	if first.toolsOpen {
		t.Fatal("second toggle should hide a pending inspector")
	}
	p.wv = second
	p.EmbedDevToolsToggle()
	p.openRequestedTools()
	if !second.toolsOpen || p.devToolsPending != first {
		t.Fatal("lost queued inspector")
	}
	p.EmbedDevToolsToggle()
	if second.toolsOpen {
		t.Fatal("queued request did not cancel")
	}
}

func TestRelativeSwitchOrdering(t *testing.T) {
	var p WebViewPanel
	for i := 0; i < 201; i++ {
		p.appendCommand(tabCommand{action: "next"})
	}
	for _, action := range []string{"previous", "close", "previous", "previous", "address"} {
		p.appendCommand(tabCommand{action: action})
	}
	if len(p.pending) != 4 || p.pending[0].step != 200 || p.pending[1].action != "close" ||
		p.pending[2].step != -2 || p.pending[3].action != "address" {
		t.Fatalf("unexpected switch ordering: %+v", p.pending)
	}
}
