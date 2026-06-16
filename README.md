# Port Scanner

A fast, concurrent **TCP connect** port scanner in Go — CLI + web UI, standard
library only.

> ⚠️ Only scan hosts you own or are authorized to test.

## Features

- Concurrent worker pool with per-connection timeouts, fully cancelable.
- Port ranges (`1-1024`), lists (`22,80,443`), mixes, or a `-top` common-ports preset.
- Open / closed / filtered classification + optional passive banner grab.
- **Watch mode** — re-scan on an interval and report only what changed (ports
  that opened or closed since the last pass).
- Text or JSON output, to stdout or a file.
- Web UI with real-time progress over Server-Sent Events; accessible (ARIA tabs,
  live regions, dark mode, reduced-motion, keyboard nav).

## Build

Requires Go 1.23+.

```bash
go build -o bin/portscan ./cmd/portscan   # or: make build
```

## CLI

```bash
portscan 127.0.0.1                                    # default ports 1-1024
portscan -host example.com -ports 22,80,443 -banner
portscan -host 10.0.0.1 -top -format json -o scan.json
portscan -host 10.0.0.1 -top -watch 30s              # monitor for changes
portscan -web -addr 127.0.0.1:8080                   # web UI
```

In watch mode the first pass prints a baseline, then each interval prints only
transitions (`+ 8080 opened`, `- 443 closed`) until you `Ctrl+C`. With
`-format json` it emits one NDJSON object per pass.

| Flag | Default | Description |
|------|---------|-------------|
| `-host` | — | Target (IP/hostname); also accepted positionally |
| `-ports` | — | `22,80,443` or `1-1024`; overrides `-start`/`-end` |
| `-start` / `-end` | `1` / `1024` | Range bounds |
| `-top` | `false` | Scan curated common ports |
| `-concurrent` | `100` | Max simultaneous connections (cap 2048) |
| `-timeout` | `500` | Per-connection timeout (ms) |
| `-banner` | `false` | Passive banner grab on open ports |
| `-format` | `text` | `text` or `json` |
| `-o` | — | Write output to a file |
| `-watch` | `0` | Re-scan on this interval (e.g. `30s`) and report changes |
| `-quiet` | `false` | Suppress progress (stderr) |
| `-web` / `-addr` | `false` / `127.0.0.1:8080` | Web UI + listen address |

Progress goes to stderr, so stdout stays pipeable: `portscan host -top -format json | jq .`

## Web API

`GET /api/scan?host=…&{ports=…|top=1|start=&end=…}&concurrent=…&timeout=…&banner=1`
streams SSE `progress` / `open` / `done` / `error` events.

## Docker

```bash
docker build -t portscan .
docker run --rm -p 8080:8080 portscan        # web UI
docker run --rm portscan -host 1.1.1.1 -top  # one-off scan
```

## Layout

```
cmd/portscan/      CLI, flag parsing, output
internal/scanner/  engine, port/host parsing, service names
internal/web/      HTTP handlers + embedded UI (//go:embed)
```

`make check` runs gofmt + vet + tests (also CI). It's a TCP connect scan, so no
privileges needed: open = handshake completes, closed = refused, filtered = timeout.

## License

[MIT](LICENSE)
