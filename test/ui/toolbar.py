"""Run with Python, Playwright and its Chromium browser installed."""

from pathlib import Path
from playwright.sync_api import sync_playwright


UI = Path(__file__).resolve().parents[2] / "pkg" / "browser" / "ui"


def test_toolbar(page):
    html = (UI / "toolbar.html").read_text(encoding="utf-8")
    page.set_content("""<script>
        window.commands = [];
        window.__tbOnLoad = () => {};
        window.__tbCommand = (...args) => commands.push(args);
        window.__tbIsMaximized = window.__tbIsBookmarked = async () => false;
        window.__tbGetBlockedCount = async () => 0;
    </script>""" + html.replace("GS_SEARCH_URL", "null"))
    page.evaluate("""() => {
        window.tabs = Array.from({length: 200}, (_, i) => ({
            id: i+1, title: 'Page '+i, url: 'https://example.com/'+i
        }));
        _tbRender({tabs,current:1},false);
    }""")
    page.locator("#addr").fill("unfinished search")
    page.evaluate("""() => {
        tablist.scrollLeft = 800;
        tabs[8].title = "background";
        _tbUpdate(tabs[8],false);
        tabs.push({id:201,title:"New Tab",url:"ghost://newtab"});
        _tbRender({tabs,current:1},false);
    }""")
    assert page.locator("#addr").input_value() == "unfinished search"
    assert page.evaluate("tablist.scrollLeft") == 800
    assert page.locator('[data-id="9"] span').text_content() == "background"
    page.evaluate("""() => {
        for (const tab of tabs) _tbUpdate(tab,true);
    }""")
    animated = page.evaluate('''() => {
        _tbUpdate(tabs[199],true);
        _tbUpdate(tabs[200],true);
        return document.getAnimations().some(a => a.animationName === "select-tab");
    }''')
    assert animated == page.evaluate("matchMedia('(prefers-reduced-motion:no-preference)').matches")
    active = page.locator('.tab.active[aria-selected="true"]')
    assert active.count() == 1 and active.get_attribute("data-id") == "201"
    assert page.locator("#addr").input_value() == ""
    assert page.evaluate("""() => {
        const a = document.querySelector('.active').getBoundingClientRect();
        const b = tablist.getBoundingClientRect();
        return a.left >= b.left - 1 && a.right <= b.right + 1;
    }""")
    active.locator("button").click()
    assert page.evaluate("commands.pop()") == ["close", 201, ""]
    page.evaluate("() => { tabs.pop(); _tbRender({tabs,current:200},false); }")
    assert page.locator("#addr").input_value() == "https://example.com/199"
    assert active.get_attribute("data-id") == "200"


def test_overlay(page):
    page.goto("about:blank")
    page.set_content((UI / "newtab.html").read_text(encoding="utf-8"))
    script = (UI / "scripts" / "overlay.js").read_text(encoding="utf-8")
    page.add_script_tag(content=script.replace("GS_SEARCH_URL", "null"))
    page.evaluate("""() => {
        const policy = document.createElement('meta');
        policy.httpEquiv = 'Content-Security-Policy';
        policy.content = "require-trusted-types-for 'script'";
        document.head.appendChild(policy);
        _gsOpenFind();
    }""")
    assert page.locator("#_gs_fi").is_visible()
    page.keyboard.press("Escape")
    assert not page.locator("#_gs_fi").is_visible()
    assert page.locator("#_gs_dl_shelf").count() == 0
    page.evaluate("_gsDlToggle()")
    shelf = page.locator("#_gs_dl_shelf")
    assert "No downloads yet." in shelf.text_content()
    page.evaluate("_gsDlToggle()")
    assert shelf.evaluate("el => el.inert")
    page.evaluate("_gsDlToggle([{Filename:'sample.txt',State:1}])")
    assert "sample.txt" in shelf.text_content()
    page.evaluate("_gsDlToggle()")
    assert shelf.evaluate("el => el.inert")
    page.mouse.click(180, 62, button="right")
    menu = page.locator("#_gs_ctx")
    assert menu.is_visible()
    page.keyboard.press("Escape")
    assert not menu.is_visible()


def test_live_pages(page):
    root = UI / "pages"
    layout = (root / "layout.html").read_text(encoding="utf-8")
    for name in ("network", "audit", "downloads", "privacy", "profiles",
                 "settings", "bookmarks", "history"):
        css = (root / (name + ".css")).read_text(encoding="utf-8")
        body = (root / (name + ".html")).read_text(encoding="utf-8")
        page.goto("about:blank")
        page.set_content("""<script>
            window.reads = 0;
            window.__ghostGetHistory = window.__ghostGetBookmarks =
            window.__ghostListProfiles = window.__ghostGetProfile =
            window.__ghostGetAuditLog = window.__ghostGetNetworkLog =
            window.__ghostGetDownloads = window.__ghostGetPrivacyData =
                async () => { reads++; return "[]"; };
        </script>""" + layout.replace("{{BODY}}", body).replace("{{CSS}}", css))
        assert page.evaluate("document.documentElement.scrollWidth <= innerWidth"), name
        if name in ("profiles", "settings", "bookmarks", "history"):
            continue
        assert page.evaluate("reads") == 1
        page.evaluate("""() => {
            Object.defineProperty(document, 'hidden', {value:true,configurable:true});
            document.dispatchEvent(new Event('visibilitychange'));
        }""")
        assert page.evaluate("reads") == 1
        page.evaluate("""() => {
            delete document.hidden;
            document.dispatchEvent(new Event('visibilitychange'));
        }""")
        assert page.evaluate("reads") == 2


if __name__ == "__main__":
    with sync_playwright() as pw:
        browser = pw.chromium.launch()
        errors = []
        for width, motion in [(1100, "no-preference"), (420, "reduce")]:
            page = browser.new_page(viewport={"width": width, "height": 82},
                                    reduced_motion=motion)
            page.on("pageerror", lambda error: errors.append(str(error)))
            test_toolbar(page)
            test_overlay(page)
            page.set_viewport_size({"width": 330, "height": 520})
            test_live_pages(page)
            page.close()
        browser.close()
        assert not errors, errors
        print("Toolbar and live page checks passed")
