# AGENTS.md

Guide for agents/humans editing this repo. A small, std-lib-only Go TCP connect
scanner with a CLI (`portscan`) and a web UI. Favor readable, idiomatic code;
adding a dependency needs justification.

## Layout

```
cmd/portscan/      CLI: flags, output, watch loop
internal/scanner/  engine, port-spec & host parsing, service names, scan diffing
internal/web/      HTTP handlers + embedded assets (assets/*, //go:embed)
```

Watch mode (`-watch`) re-scans on an interval and reports transitions via
`scanner.DiffOpen` (open-port set difference between consecutive scans).

## Rules

- **Pure validation**: `scanner.ValidateHost` does no I/O. DNS happens once in
  `Scan` (`resolveHost`), not per port.
- **Bounded & cancelable**: use the worker pool; every scan honors `context`.
- **Web assets are real files** in `internal/web/assets`, embedded via `//go:embed`.
  Never build HTML with `fmt.Fprintf` (format-verb corruption).
- **No telemetry; scan only what the user asked for.**

## Workflow

```bash
make check     # gofmt + vet + test (what CI runs)
make build     # -> bin/portscan
make run-web
```

- gofmt clean and `go vet` clean are required.
- Table-driven tests. Pure parsers (`ParsePorts`, `ValidateHost`) need no network;
  engine tests use a real `127.0.0.1:0` listener.
- **Verification runs must target loopback only** (small ranges). Build/vet/test
  are always fine.

## Out of scope (unless asked)

Raw-socket SYN scanning (needs privileges), UDP scanning.
