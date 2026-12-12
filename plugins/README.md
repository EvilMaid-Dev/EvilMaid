## Plugins

Optional integrations that connect EvilMaid with other tools.

### Burp Suite

- **Path**: `plugins/burp-suite/evilmaid-burp-extension/`
- **Build**: `bash build-mvn.sh` → `dist/evilmaid-burp-extension.jar`
- **Docs**: `README.md` / `README.zh-CN.md`

### Browser (Chrome / Edge)

- **Path**: `plugins/browser-extension/evilmaid-browser-extension/`
- **Version**: **0.3.11**
- **Install**: `chrome://extensions/` → Load unpacked → F12 → **EvilMaid** tab
- **Package**: `bash package.sh` → `dist/evilmaid-browser-extension.zip`
- **Docs**: `README.zh-CN.md` (full) / `README.md` (summary)

#### Highlights (v0.3.x)

| Feature | Description |
|---------|-------------|
| Token expiry | Remaining time + 30s validate probe; detects server restart / unreachable |
| Capture pause | **● Capturing** / **○ Paused** — stop recording without closing DevTools |
| HTTP/1.1 display | Raw HAR in memory; UI + AI prompt normalized (no `:method` pseudo-headers) |
| Collapsible conn bar | Host/Port/Validate collapses after success |
| Popup | Read-only endpoint + connection status |
| Performance | XHR-only filter, no body read for static assets, rAF-throttled stream UI |
| Data caps | 200 captures/tab, 50 test runs, 512KB progress — all in-memory |
