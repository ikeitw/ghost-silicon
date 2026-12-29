"""Windows native stress test. Build first, then run with Python, psutil and Playwright."""
import argparse
import json
import math
import os
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
import queue
import subprocess
import tempfile
import threading
import time
import uuid

import psutil
from playwright.sync_api import sync_playwright


ROOT = Path(__file__).resolve().parents[2]
FIXTURE = b"""<!doctype html><meta charset=utf-8>
<style>body{background:#15232c;color:white;font:18px system-ui}input{position:fixed;top:10px}</style>
<input><main></main><script>
const id=Number(location.pathname.slice(1));
document.title='Fixture '+id;
const input=document.querySelector('input');
input.value=crypto.randomUUID();
document.querySelector('main').innerHTML=('<p>Local page '+id+' with retained document state</p>').repeat(250);
scrollTo(0,200+id);
function report(event){
  navigator.sendBeacon('/event',JSON.stringify({
    event,id,token:input.value,y:scrollY,at:performance.timeOrigin+performance.now()
  }));
}
report('load');
document.addEventListener('visibilitychange',()=>{
  if(!document.hidden)requestAnimationFrame(()=>requestAnimationFrame(()=>report('frame')));
});
</script>"""


class Fixture(BaseHTTPRequestHandler):
    def log_message(self, *_):
        pass

    def do_GET(self):
        if not self.path[1:].isdigit():
            self.send_error(404)
            return
        self.send_response(200)
        self.send_header("Content-Type", "text/html")
        self.end_headers()
        self.wfile.write(FIXTURE)

    def do_POST(self):
        data = self.rfile.read(int(self.headers["Content-Length"]))
        self.server.events.put(json.loads(data))
        self.send_response(204)
        self.end_headers()


def connect(pw, folder, pattern, selector):
    deadline = time.monotonic() + 20
    while time.monotonic() < deadline:
        for path in folder.glob(pattern):
            lines = path.read_text().splitlines()
            if len(lines) != 2:
                continue
            port, endpoint = lines
            browser = pw.chromium.connect_over_cdp(f"ws://127.0.0.1:{port}{endpoint}", timeout=10000)
            while time.monotonic() < deadline:
                for page in browser.contexts[0].pages:
                    page.locator(selector).first.wait_for(state='attached', timeout=15000)
                    return page
                time.sleep(.1)
        time.sleep(.1)
    raise TimeoutError(selector)


def memory(pid, stage):
    root = psutil.Process(pid)
    private = resident = count = 0
    for proc in [root] + root.children(recursive=True):
        try:
            info = proc.memory_full_info()
        except psutil.NoSuchProcess:
            continue
        count += 1
        private += info.private
        resident += info.uss
    print(f"{stage}: {count} processes, private commit {private / 2**20:.0f} MiB, "
          f"unique resident {resident / 2**20:.0f} MiB", flush=True)


def timings(label, samples):
    values = sorted(samples)
    print(label, len(values), "samples, median/p95/max ms:",
          *(round(values[math.ceil(q*len(values))-1], 1) for q in (.5, .95, 1)),
          "over 100 ms:", sum(v > 100 for v in values), flush=True)


SWITCH = """async id => {
  const started=performance.timeOrigin+performance.now();
  document.querySelector('[data-id="'+id+'"]').click();
  while(document.querySelector('.active')?.dataset.id!==String(id)){
    if(performance.timeOrigin+performance.now()-started>5000)throw Error('selection timeout '+id);
    await new Promise(requestAnimationFrame);
  }
  await new Promise(requestAnimationFrame);
  const el=document.querySelector('.active'), a=el.getBoundingClientRect(), b=tablist.getBoundingClientRect();
  if(document.querySelectorAll('.active').length!==1 || a.left<b.left-1 || a.right>b.right+1 ||
     !addr.value.endsWith('/'+id))throw Error('toolbar mismatch '+id+' '+addr.value);
  return [started,performance.timeOrigin+performance.now()-started];
}"""


def exercise(page, proc, server, count, cycle):
    url = f"http://127.0.0.1:{server.server_port}/"
    page.set_default_timeout(12000)
    tokens = {}
    # Tab 1 stays open. Closed IDs are never reused in the same window.
    offset = cycle * (count - 1)
    ids = [1, *range(offset + 2, offset + count + 1)]
    for i in ids:
        if i % 10 == 0 and psutil.virtual_memory().available < 2 * 2**30:
            raise RuntimeError("Low system memory")
        page.evaluate("([cmd,url])=>{__tbCommand(cmd,1,url)}",
                      ["navigate" if i == 1 else "open", url+str(i)])
        page.wait_for_function("i=>document.querySelector('.active span')?.textContent==='Fixture '+i", arg=i)
        event = server.events.get(timeout=10)
        while cycle and i == 1 and event["event"] == "frame":
            event = server.events.get(timeout=10)
        assert event["event"] == "load" and event["id"] == i, event
        tokens[i] = event["token"]
        if i == 1 or i - offset in (25, 50, count):
            memory(proc.pid, f"{1 if i == 1 else i-offset} live")
    time.sleep(7)
    memory(proc.pid, "idle")
    for run in ("cold", "repeat"):
        toolbar, frames = [], []
        for i in ids:
            start, elapsed = page.evaluate(SWITCH, i)
            event = server.events.get(timeout=8)
            assert event["event"] == "frame" and event["id"] == i, event
            assert event["token"] == tokens[i] and abs(event["y"]-200-i) <= 1, event
            toolbar.append(elapsed)
            frames.append(event["at"]-start)
        timings(run+" toolbar", toolbar)
        timings(run+" page", frames)
    memory(proc.pid, "switched")
    burst = page.evaluate("""async n=>{
        const start=performance.now();
        // Address focus is a barrier after the switch commands. Count the
        // final selection, even if intermediate tabs were never painted.
        addr.blur();
        for(let i=0;i<n;i++)__tbCommand('next',0,'');
        __tbCommand('address',0,'');
        while(document.activeElement!==addr){
            if(performance.now()-start>30000)throw Error('incomplete burst');
            await new Promise(requestAnimationFrame);
        }
        return performance.now()-start;
    }""", 2*count+1)
    print(f"Burst of {2*count+1} commands in {burst:.0f} ms", flush=True)
    assert page.locator(".active").get_attribute("data-id") == "1"
    page.evaluate("ids=>{for(const id of ids)__tbCommand('close',id,'')}", ids[:0:-1])
    page.wait_for_function("document.querySelectorAll('.tab').length===1", timeout=60000)
    time.sleep(6)
    memory(proc.pid, "one left")


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--tabs", default=100, type=int)
    parser.add_argument("--rounds", default=1, type=int)
    args = parser.parse_args()
    if args.rounds < 1:
        parser.error("Use at least one round")
    if args.tabs < 2:
        parser.error("Use at least two tabs")
    with tempfile.TemporaryDirectory(ignore_cleanup_errors=True) as tmp, sync_playwright() as pw, \
            ThreadingHTTPServer(("127.0.0.1", 0), Fixture) as server:
        server.events = queue.Queue()
        threading.Thread(target=server.serve_forever, daemon=True).start()
        env = dict(os.environ, GS_DATA_DIR=tmp, GS_PIPE_NAME=r"\\.\pipe\stress-"+str(uuid.uuid4()),
                   WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS="--remote-debugging-port=0")
        with open(Path(tmp)/"run.log", "wb") as log:
            proc = subprocess.Popen([ROOT/"bin/ghost-silicon.exe", "-config", ROOT/"configs/ghost-silicon.yaml"],
                                    cwd=tmp, env=env, stdout=log, stderr=subprocess.STDOUT)
            try:
                wizard = connect(pw, Path(tmp), "sessions/*/EBWebView/DevToolsActivePort", "#pname")
                wizard.evaluate("() => {setTimeout(launch,100)}")
                page = connect(pw, Path(tmp), "browser-profiles/*/.toolbar/EBWebView/DevToolsActivePort", ".tab")
                errors = []
                page.on("pageerror", lambda exc: errors.append(str(exc)))
                for cycle in range(args.rounds):
                    print("Round", cycle+1, flush=True)
                    exercise(page, proc, server, args.tabs, cycle)
                page.evaluate("() => {setTimeout(__tbClose,100)}")
                assert proc.wait(timeout=15) == 0
                state = json.loads(next(Path(tmp).glob("browser-profiles/*/tabs.json")).read_text())
                assert len(state["tabs"]) == 1 and state["current"] == 1
                assert not errors, errors
                print("PASS")
            finally:
                server.shutdown()
                if proc.poll() is None:
                    proc.terminate()
                    proc.wait()
                time.sleep(1)


if __name__ == "__main__":
    main()
