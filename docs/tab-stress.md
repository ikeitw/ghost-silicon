# Windows tab stress test

[stress.py](../test/ui/stress.py) drives the compiled browser through its setup and toolbar WebView2 environments. It uses a temporary data directory, a unique pipe and ephemeral debugging ports for the test process. Keep its window visible for frame measurements. The pages come from a loopback HTTP server. No external accounts are needed.

With Python, Playwright and psutil installed, run the following from the repository root in PowerShell.

```powershell
.\scripts\build.ps1
python test/ui/stress.py --tabs 100 --rounds 2
```

Each round opens live documents containing a form, a random token and enough content to scroll. After seven idle seconds, two passes select each tab. The test checks the active highlight, tab visibility in the strip, address, original form value and scroll position. Then it sends a burst of next-tab commands, checks the final selection after an address-focus command, closes all but one tab and samples memory six seconds later. The final shutdown check reads `tabs.json`.

## Results on this Windows workstation

Browser code at `cec2ec5` completed two 100-tab rounds in the same process. Each round reached 112 processes and returned to 13 after closing 99 tabs. All 400 individual switch checks passed.

| Stage | Unique resident MiB, rounds 1 / 2 | Private commit MiB, rounds 1 / 2 |
| --- | ---: | ---: |
| 100 pages loaded | 1,029 / 1,006 | 3,415 / 3,473 |
| After idle | 616 / 541 | 3,360 / 3,401 |
| After switching | 975 / 939 | 3,418 / 3,467 |
| One tab remaining | 342 / 309 | 577 / 698 |

These are snapshots across the browser process tree. Unique resident memory excludes shared pages. Private commit includes memory that can be outside physical RAM. A fresh single tab measured 136 MiB resident and 297 MiB committed. Closing tabs left some memory above that starting point. In a separate three-round test with 50 tabs, post-close resident memory measured 304, 278 and 262 MiB.

| Latency across four 100-switch passes | Median range | 95th percentile range | Maximum |
| --- | ---: | ---: | ---: |
| Page frame callbacks | 10.4–10.9 ms | 10.9–11.4 ms | 17.7 ms |
| Toolbar selection and subsequent frame | 32.0–32.3 ms | 38.9–40.1 ms | 46.0 ms |

The page reports its second animation frame callback after becoming visible. The toolbar checks selection on animation frames and waits one more frame. These timings start at a scripted tab click and measure different events. They cannot establish physical display latency or guarantee the absence of single-frame artifacts.

The 201-command burst took 6,654 ms on `307c03e` and 46 and 57 ms in the updated rounds. The [command queue](../pkg/browser/tab_manager_windows.go) combines consecutive relative switches within a five-millisecond window. It computes the resulting selection before a different command runs. This avoids displaying every intermediate tab in a burst. The individual timing passes still visit every tab.

The workload uses lightweight local documents on one origin. Video, complex web apps, different sites, hardware and WebView2 versions can change the results.
