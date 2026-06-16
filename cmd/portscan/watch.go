package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"sync"
	"time"

	"github.com/MikeRicketts/tcp-port-scanner/internal/scanner"
)

// runWatch repeatedly scans on an interval, reporting the open-port baseline on
// the first pass and only the changes (ports that opened or closed) thereafter.
// It runs until ctx is canceled.
func runWatch(ctx context.Context, out io.Writer, opts scanner.Options, interval time.Duration, asJSON bool) error {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	var prev []scanner.PortResult
	first := true
	for {
		open, err := collectOpen(ctx, opts)
		if ctx.Err() != nil {
			fmt.Fprintln(out)
			return nil
		}
		if err != nil {
			fmt.Fprintf(out, "[%s] scan error: %v\n", now(), err)
		} else if first {
			writeBaseline(out, asJSON, opts.Host, open)
			first = false
			prev = open
		} else {
			writeChanges(out, asJSON, opts.Host, scanner.DiffOpen(prev, open))
			prev = open
		}

		select {
		case <-ctx.Done():
			fmt.Fprintln(out)
			return nil
		case <-ticker.C:
		}
	}
}

// collectOpen runs one scan and returns its open ports, sorted by port.
func collectOpen(ctx context.Context, opts scanner.Options) ([]scanner.PortResult, error) {
	var (
		mu   sync.Mutex
		open []scanner.PortResult
	)
	_, err := scanner.Scan(ctx, opts, scanner.Callbacks{
		OnOpen: func(p scanner.PortResult) {
			mu.Lock()
			open = append(open, p)
			mu.Unlock()
		},
	})
	sort.Slice(open, func(i, j int) bool { return open[i].Port < open[j].Port })
	return open, err
}

func now() string { return time.Now().Format("15:04:05") }

func writeBaseline(out io.Writer, asJSON bool, host string, open []scanner.PortResult) {
	if asJSON {
		writeJSONLine(out, map[string]any{
			"time": time.Now(), "event": "baseline", "target": host, "open_ports": nonNil(open),
		})
		return
	}
	fmt.Fprintf(out, "[%s] baseline — %s: %d open", now(), host, len(open))
	if len(open) > 0 {
		fmt.Fprintf(out, " (%s)", portsLabel(open))
	}
	fmt.Fprintln(out)
}

func writeChanges(out io.Writer, asJSON bool, host string, changes []scanner.Change) {
	if asJSON {
		writeJSONLine(out, map[string]any{
			"time": time.Now(), "event": "changes", "target": host, "changes": nonNilChanges(changes),
		})
		return
	}
	if len(changes) == 0 {
		fmt.Fprintf(out, "[%s] no changes\n", now())
		return
	}
	for _, c := range changes {
		sign := "+"
		if c.Transition == scanner.Closed {
			sign = "-"
		}
		fmt.Fprintf(out, "[%s] %s %d %s (%s)\n", now(), sign, c.Port, c.Transition, c.Service)
	}
}

func portsLabel(open []scanner.PortResult) string {
	out := ""
	for i, p := range open {
		if i > 0 {
			out += ", "
		}
		out += fmt.Sprintf("%d %s", p.Port, p.Service)
	}
	return out
}

func writeJSONLine(out io.Writer, v any) {
	if b, err := json.Marshal(v); err == nil {
		fmt.Fprintln(out, string(b))
	}
}

func nonNil(p []scanner.PortResult) []scanner.PortResult {
	if p == nil {
		return []scanner.PortResult{}
	}
	return p
}

func nonNilChanges(c []scanner.Change) []scanner.Change {
	if c == nil {
		return []scanner.Change{}
	}
	return c
}
