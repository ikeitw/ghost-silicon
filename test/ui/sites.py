"""Opt-in live WebView2 test. Uses Python, psutil, websocket-client and Playwright on Windows."""
import argparse
import json
import os
from pathlib import Path
import subprocess
import tempfile
import time
import uuid
from urllib.parse import urlsplit
from urllib.request import urlopen

import websocket

import psutil
from playwright.sync_api import sync_playwright

from stress import ROOT, connect, memory, timings


# The field is attached to an offscreen shadow tree, outside site forms.
# No keystrokes or submissions are sent to the site.
INSTALL = """key => {
    const field = document.createElement('input');
    field.value = key;
    const host = document.createElement('div');
    host.style.cssText='all:initial;position:fixed;left:-500px;top:0;pointer-events:none;opacity:0';
    const root = host.attachShadow({mode:'closed'});
    const marker = document.createElement('div');
    marker.style.cssText='display:block;width:100px;height:100px;overflow:hidden';
    const spacer=document.createElement('div');
    spacer.style.cssText='all:initial;display:block;height:500px';
    marker.appendChild(spacer);
    field.tabIndex=-1;
    spacer.appendChild(field);
    root.appendChild(marker);
    document.body.appendChild(host);
    marker.scrollTop=80;
    const state = {field, marker, origin:performance.timeOrigin, frame:0};
    window[key] = state;
    addEventListener('scroll',()=>{if(document.hidden)state.hiddenY=scrollY;},{passive:true});
    document.addEventListener('visibilitychange',()=>{
        if(document.hidden){state.hiddenY=scrollY;return;}
        state.visibleY=scrollY;
        requestAnimationFrame(()=>requestAnimationFrame(()=>{
            state.frame = performance.timeOrigin+performance.now();
        }));
    });
    if(document.scrollingElement?.scrollHeight > innerHeight + 180)scrollTo({top:180,behavior:'instant'});
    state.hiddenY=scrollY;
    return [state.origin,scrollY,history.length,marker.scrollTop];
}"""

READY = """() => {
    const status=performance.getEntriesByType('navigation')[0]?.responseStatus;
    return location.protocol==='https:' && status>=200 && status<300 &&
        document.readyState!=='loading' && document.body?.innerText.trim().length>40 &&
        !/just a moment|access denied|robot check|captcha|attention required/i.test(document.title);
}"""

SELECT = """async id => {
    const start=performance.timeOrigin+performance.now();
    const tab=document.querySelector('[data-id="'+id+'"]');
    tab.click();
    while(!tab.classList.contains('active')){
        if(performance.timeOrigin+performance.now()-start>5000)throw Error('timeout '+id);
        await new Promise(requestAnimationFrame);
    }
    await new Promise(requestAnimationFrame);
    const a=tab.getBoundingClientRect(), b=tablist.getBoundingClientRect();
    if(document.querySelectorAll('.active').length!==1 || a.left<b.left-1 || a.right>b.right+1 ||
        addr.value!==tab.dataset.url)throw Error('toolbar mismatch '+id);
    return [start,performance.timeOrigin+performance.now()-start];
}"""


def targets(port):
    with urlopen(f"http://127.0.0.1:{port}/json/list", timeout=5) as response:
        return {p['id']: p['webSocketDebuggerUrl'] for p in json.load(response)
                if p['type'] == 'page'}


class Document:
    # A short-lived DevTools session avoids Playwright's focus emulation on
    # hidden tabs. Only the toolbar is driven with Playwright.
    def __init__(self, endpoint):
        self.endpoint = endpoint

    def evaluate(self, fn, arg=None):
        ws = websocket.create_connection(self.endpoint, suppress_origin=True, timeout=5)
        try:
            ws.send(json.dumps(dict(id=1, method='Runtime.evaluate', params=dict(
                expression=f"({fn})({json.dumps(arg)})", returnByValue=True))))
            while True:
                result = json.loads(ws.recv())
                if result.get("id") == 1:
                    if 'error' in result or 'exceptionDetails' in result['result']:
                        raise ValueError(str(result.get("error") or result["result"]["exceptionDetails"])[:250])
                    return result['result']['result'].get('value')
        finally:
            ws.close()

    def wait(self, fn, seconds, arg=None):
        end = time.monotonic() + seconds
        while time.monotonic() < end:
            if self.evaluate(fn, arg):
                return
            time.sleep(.15)
        raise TimeoutError('document condition timed out')


def exercise(bar, port, pid, count, hosts):
    pages = {}
    states = {}
    seen = set()
    known = set()
    index = 0
    while len(pages) < count:
        batch = []
        for _ in range(min(5, count-len(pages))):
            if psutil.virtual_memory().available < 2 * 2**30:
                raise RuntimeError("Less than 2 GiB available")
            if index >= len(hosts):
                raise RuntimeError(f"Only {len(pages)} sites loaded")
            host = hosts[index]
            index += 1
            url = "https://" + host + "/"
            bar.evaluate("([cmd,url])=>__tbCommand(cmd,1,url)",
                         ["navigate" if index == 1 else "open",url])
            deadline = time.monotonic()+15
            while True:
                current = targets(port)
                new = set(current) - known
                if new:
                    assert len(new)==1, new
                    view = Document(current[new.pop()])
                    known.update(current)
                    break
                if time.monotonic()>deadline:
                    raise TimeoutError(host)
                time.sleep(.05)
            bar.wait_for_function("id=>Number(document.querySelector('.active')?.dataset.id)===id",
                                  arg=index, timeout=10000)
            batch.append((index, host, view))
        for tab, host, view in batch:
            try:
                view.wait(READY, 8)
                final = urlsplit(view.evaluate("()=>location.href")).hostname
                if not final or final.removeprefix('www.') in seen:
                    raise ValueError("duplicate")
                key = uuid.uuid4().hex
                states[tab] = (key, view.evaluate(INSTALL, key))
                if states[tab][1][3]!=80:
                    raise ValueError("could not initialize independent scroll marker")
            except (OSError, ValueError, websocket.WebSocketException) as exc:
                print("skip", host, str(exc).splitlines()[0], flush=True)
                bar.evaluate("id=>__tbCommand('close',id,'')", tab)
                continue
            assert view.evaluate("()=>typeof __ghostClearHistory === 'undefined'")
            seen.add(final.removeprefix('www.'))
            pages[tab] = (host, view)
        print("loaded", len(pages), flush=True)
        if len(pages) >= 25 and len(pages)%25 < 5:
            memory(pid, "loading")
    # If the last attempted site failed, the close command may have selected
    # a different neighbor. Always start the first sweep on the final tab.
    last = next(reversed(pages))
    bar.evaluate("id=>__tbCommand('select',id,'')", last)
    bar.wait_for_function("id=>Number(document.querySelector('.active')?.dataset.id)===id", arg=last)
    print("sites", " ".join(host for host, _ in pages.values()), flush=True)
    time.sleep(8)
    memory(pid, "idle")
    failures = []
    shifts = []
    for run in ("cold", "repeat"):
        toolbar, frames = [], []
        for tab, (host, view) in pages.items():
            key, (origin, y, history, marker) = states[tab]
            start, elapsed = bar.evaluate(SELECT, tab)
            toolbar.append(elapsed)
            try:
                view.wait("([k,t])=>!window[k]||window[k].frame>=t", 2, [key, start])
                state = view.evaluate("""k=>window[k] && [window[k].field.isConnected ? window[k].field.value : null,
                    performance.timeOrigin, scrollY,history.length,window[k].frame,window[k].hiddenY,window[k].visibleY,window[k].marker.scrollTop,document.hidden]""", key)
                if not state or state[:2] != [key, origin] or state[-1]:
                    failures.append((host, "document or field", run))
                    continue
                frames.append(state[4]-start)
                if frames[-1]>100:
                    print("slow",run,host,round(frames[-1]),flush=True)
                if marker!=80 or state[7]!=marker or state[3]!=history:
                    failures.append((host, "marker/history", run, marker, state[7], history, state[3]))
                if abs(state[2]-y)>1 or abs(state[5]-state[6])>1:
                    shifts.append((host,run,y,state[5],state[6],state[2]))
            except (OSError, ValueError, websocket.WebSocketException) as exc:
                failures.append((host, str(exc).splitlines()[0], run))
        timings(run+" toolbar", toolbar)
        if frames:
            timings(run+" page", frames)
    memory(pid, "switched")
    print("site scroll (initial, hidden, visible, measured)", shifts, flush=True)
    print("state failures", failures, flush=True)
    bar.evaluate("ids=>{for(const id of ids)__tbCommand('close',id,'')}", list(pages)[:0:-1])
    bar.wait_for_function("document.querySelectorAll('.tab').length===1", timeout=90000)
    time.sleep(6)
    memory(pid, "one left")
    return failures


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--tabs", type=int, default=100)
    parser.add_argument("--sites", type=Path, default=Path(__file__).with_name("sites.txt"))
    args = parser.parse_args()
    hosts = args.sites.read_text().split()
    if not 2 <= args.tabs <= len(hosts):
        parser.error("Choose between 2 and the number of listed sites")
    with tempfile.TemporaryDirectory(ignore_cleanup_errors=True) as tmp, sync_playwright() as pw:
        env = dict(os.environ, GS_DATA_DIR=tmp, GS_PIPE_NAME=r"\\.\pipe\sites-"+str(uuid.uuid4()),
                   WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS="--remote-debugging-port=0")
        with open(Path(tmp)/"run.log", "wb") as log:
            proc = subprocess.Popen([ROOT/"bin/ghost-silicon.exe", "-config", ROOT/"configs/ghost-silicon.yaml"],
                                    cwd=tmp, env=env, stdout=log, stderr=subprocess.STDOUT)
            try:
                wizard = connect(pw, Path(tmp), "sessions/*/EBWebView/DevToolsActivePort", "#pname")
                wizard.evaluate("() => {setTimeout(launch,100)}")
                bar = connect(pw, Path(tmp), "browser-profiles/*/.toolbar/EBWebView/DevToolsActivePort", ".tab")
                port = int(next(Path(tmp).glob("browser-profiles/*/EBWebView/DevToolsActivePort")).read_text().splitlines()[0])
                errors = []
                bar.on("pageerror", lambda exc: errors.append(str(exc)))
                failures = exercise(bar, port, proc.pid, args.tabs, hosts)
                bar.evaluate("() => {setTimeout(__tbClose,100)}")
                proc.wait(timeout=20)
                assert proc.returncode == 0 and not errors and not failures, (errors, failures)
                print("PASS: live documents, fields, history length and independent scroll markers")
            finally:
                if proc.poll() is None:
                    proc.terminate()
                    proc.wait()
                time.sleep(1)


if __name__ == "__main__":
    main()
