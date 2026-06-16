// Command portscan is a fast, concurrent TCP port scanner with a CLI and an
// optional web interface.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"sort"
	"sync"
	"syscall"
	"time"

	"github.com/MikeRicketts/tcp-port-scanner/internal/scanner"
	"github.com/MikeRicketts/tcp-port-scanner/internal/web"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	fs := flag.NewFlagSet("portscan", flag.ContinueOnError)
	var (
		webMode     = fs.Bool("web", false, "run the web interface instead of a CLI scan")
		addr        = fs.String("addr", "127.0.0.1:8080", "web interface listen address")
		host        = fs.String("host", "", "target host to scan (IP or hostname)")
		portsSpec   = fs.String("ports", "", "ports to scan, e.g. \"22,80,443\" or \"1-1024\" (overrides -start/-end)")
		startPort   = fs.Int("start", 1, "starting port (range mode)")
		endPort     = fs.Int("end", 1024, "ending port (range mode)")
		top         = fs.Bool("top", false, "scan a curated list of common ports")
		concurrency = fs.Int("concurrent", scanner.DefaultConcurrency, "maximum concurrent connections")
		timeoutMs   = fs.Int("timeout", int(scanner.DefaultTimeout.Milliseconds()), "per-connection timeout in milliseconds")
		banner      = fs.Bool("banner", false, "attempt a passive banner grab on open ports")
		format      = fs.String("format", "text", "output format: text or json")
		outPath     = fs.String("o", "", "write output to a file instead of stdout")
		quiet       = fs.Bool("quiet", false, "suppress progress output")
		watch       = fs.Duration("watch", 0, "re-scan on this interval and report changes (e.g. 30s); 0 disables")
	)
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "Usage:\n  portscan [flags] <host>\n  portscan -web [-addr host:port]\n\nExamples:")
		fmt.Fprintln(os.Stderr, "  portscan 127.0.0.1")
		fmt.Fprintln(os.Stderr, "  portscan -host example.com -ports 22,80,443 -banner")
		fmt.Fprintln(os.Stderr, "  portscan -host 10.0.0.1 -top -format json -o scan.json")
		fmt.Fprintln(os.Stderr, "  portscan -host 10.0.0.1 -top -watch 30s")
		fmt.Fprintln(os.Stderr, "  portscan -web -addr 127.0.0.1:8080\n\nFlags:")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if *webMode {
		return web.Serve(ctx, web.Config{Addr: *addr})
	}

	target := *host
	if target == "" && fs.NArg() > 0 {
		target = fs.Arg(0)
	}
	if target == "" {
		fs.Usage()
		return fmt.Errorf("no host specified")
	}
	if err := scanner.ValidateHost(target); err != nil {
		return err
	}
	if *format != "text" && *format != "json" {
		return fmt.Errorf("invalid -format %q (want text or json)", *format)
	}

	ports, err := selectPorts(*top, *portsSpec, *startPort, *endPort)
	if err != nil {
		return err
	}

	out := os.Stdout
	if *outPath != "" {
		f, err := os.Create(*outPath)
		if err != nil {
			return fmt.Errorf("create output file: %w", err)
		}
		defer f.Close()
		out = f
	}

	scanOpts := scanner.Options{
		Host:        target,
		Ports:       ports,
		Concurrency: *concurrency,
		Timeout:     time.Duration(*timeoutMs) * time.Millisecond,
		Banner:      *banner,
	}

	if *watch > 0 {
		return runWatch(ctx, out, scanOpts, *watch, *format == "json")
	}

	// Progress goes to stderr so stdout stays clean for piping.
	verbose := !*quiet && *format == "text" && *outPath == ""
	var (
		mu        sync.Mutex
		openPorts []scanner.PortResult
		lastTick  time.Time
	)
	if verbose {
		fmt.Fprintf(os.Stderr, "scanning %d ports on %s...\n", len(ports), target)
	}
	cb := scanner.Callbacks{
		OnOpen: func(p scanner.PortResult) {
			mu.Lock()
			openPorts = append(openPorts, p)
			mu.Unlock()
		},
		OnProgress: func(done, total int) {
			if !verbose {
				return
			}
			now := time.Now()
			if done != total && now.Sub(lastTick) < 100*time.Millisecond {
				return
			}
			lastTick = now
			fmt.Fprintf(os.Stderr, "\rscanning... %d/%d (%d%%)", done, total, done*100/total)
			if done == total {
				fmt.Fprintln(os.Stderr)
			}
		},
	}

	summary, scanErr := scanner.Scan(ctx, scanOpts, cb)
	sort.Slice(openPorts, func(i, j int) bool { return openPorts[i].Port < openPorts[j].Port })

	if err := writeOutput(out, *format, summary, openPorts); err != nil {
		return err
	}
	if scanErr != nil {
		return fmt.Errorf("scan interrupted: %w", scanErr)
	}
	return nil
}

// selectPorts resolves the port list in priority order: -top, -ports, -start/-end.
func selectPorts(top bool, spec string, start, end int) ([]int, error) {
	switch {
	case top:
		return scanner.TopPorts(), nil
	case spec != "":
		return scanner.ParsePorts(spec)
	default:
		return scanner.ParsePorts(fmt.Sprintf("%d-%d", start, end))
	}
}
