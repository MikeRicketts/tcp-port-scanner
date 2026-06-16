// Package scanner implements a concurrent TCP connect-scan engine.
//
// It connects to each target port with the standard library dialer (a "TCP
// connect" scan), so it needs no special privileges. Scans are bounded by a
// worker pool and are fully cancelable via context.
package scanner

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
)

// Defaults and bounds for scan options.
const (
	DefaultConcurrency = 100
	DefaultTimeout     = 500 * time.Millisecond
	MaxConcurrency     = 2048
	bannerLimit        = 512
)

// Status describes the observed state of a scanned port.
type Status string

const (
	StatusOpen     Status = "open"
	StatusClosed   Status = "closed"
	StatusFiltered Status = "filtered" // no response before timeout
)

// PortResult is the outcome of scanning a single port.
type PortResult struct {
	Port    int    `json:"port"`
	Status  Status `json:"status"`
	Service string `json:"service,omitempty"`
	Banner  string `json:"banner,omitempty"`
}

// Options configures a scan.
type Options struct {
	Host        string        // target host (IP or hostname); resolved once at scan time
	Ports       []int         // explicit ports to scan (use ParsePorts)
	Concurrency int           // max simultaneous connections (<=0 uses default)
	Timeout     time.Duration // per-connection timeout (<=0 uses default)
	Banner      bool          // attempt a passive banner grab on open ports
}

// Summary aggregates counts for a completed scan.
type Summary struct {
	Target   string  `json:"target"`
	Total    int     `json:"total_ports"`
	Open     int     `json:"open"`
	Closed   int     `json:"closed"`
	Filtered int     `json:"filtered"`
	Seconds  float64 `json:"duration_seconds"`
}

// Callbacks lets callers observe a scan as it runs. All callbacks are invoked
// serially (never concurrently), so they need no internal locking. Any may be nil.
type Callbacks struct {
	OnOpen     func(PortResult)      // called once per open port, in completion order
	OnProgress func(done, total int) // called after each port completes
}

func (o *Options) normalize() {
	switch {
	case o.Concurrency <= 0:
		o.Concurrency = DefaultConcurrency
	case o.Concurrency > MaxConcurrency:
		o.Concurrency = MaxConcurrency
	}
	if o.Timeout <= 0 {
		o.Timeout = DefaultTimeout
	}
}

// Scan runs a TCP connect scan and returns a Summary. Open ports and progress
// are delivered through cb as the scan proceeds. If ctx is canceled the scan
// stops promptly and ctx.Err() is returned with the partial summary.
func Scan(ctx context.Context, opts Options, cb Callbacks) (Summary, error) {
	opts.normalize()
	summary := Summary{Target: opts.Host, Total: len(opts.Ports)}
	if summary.Total == 0 {
		return summary, errors.New("no ports to scan")
	}

	// Resolve the host once; every worker dials the resolved address.
	addr, err := resolveHost(ctx, opts.Host)
	if err != nil {
		return summary, err
	}

	workers := min(opts.Concurrency, summary.Total)
	start := time.Now()
	jobs := make(chan int)
	var wg sync.WaitGroup
	var mu sync.Mutex // guards counters and serializes callbacks

	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for port := range jobs {
				res := scanPort(ctx, addr, port, opts.Timeout, opts.Banner)

				mu.Lock()
				switch res.Status {
				case StatusOpen:
					summary.Open++
				case StatusClosed:
					summary.Closed++
				case StatusFiltered:
					summary.Filtered++
				}
				if res.Status == StatusOpen && cb.OnOpen != nil {
					cb.OnOpen(res)
				}
				if cb.OnProgress != nil {
					cb.OnProgress(summary.Open+summary.Closed+summary.Filtered, summary.Total)
				}
				mu.Unlock()
			}
		}()
	}

feed:
	for _, port := range opts.Ports {
		select {
		case <-ctx.Done():
			break feed
		case jobs <- port:
		}
	}
	close(jobs)
	wg.Wait()

	summary.Seconds = time.Since(start).Seconds()
	return summary, ctx.Err()
}

// scanPort attempts a single TCP connection and classifies the result.
func scanPort(ctx context.Context, host string, port int, timeout time.Duration, banner bool) PortResult {
	dialer := net.Dialer{Timeout: timeout}
	conn, err := dialer.DialContext(ctx, "tcp", net.JoinHostPort(host, strconv.Itoa(port)))
	if err != nil {
		return PortResult{Port: port, Status: classify(err)}
	}
	defer conn.Close()

	res := PortResult{Port: port, Status: StatusOpen, Service: ServiceName(port)}
	if banner {
		res.Banner = grabBanner(conn, timeout)
	}
	return res
}

// classify maps a dial error to a status: timeout means filtered (dropped),
// anything else (typically connection refused) means closed.
func classify(err error) Status {
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return StatusFiltered
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return StatusFiltered
	}
	return StatusClosed
}

// grabBanner reads whatever a service volunteers on connect (passive, sends
// nothing) and returns it as a single clean line, or "" if nothing arrives.
func grabBanner(conn net.Conn, timeout time.Duration) string {
	_ = conn.SetReadDeadline(time.Now().Add(timeout))
	buf := make([]byte, bannerLimit)
	n, _ := conn.Read(buf)
	if n == 0 {
		return ""
	}
	s := string(buf[:n])
	if i := strings.IndexAny(s, "\r\n"); i >= 0 {
		s = s[:i]
	}
	s = strings.Map(func(r rune) rune {
		if unicode.IsPrint(r) {
			return r
		}
		return -1
	}, s)
	return strings.TrimSpace(s)
}

// resolveHost returns an IP to dial. IP inputs pass through unchanged;
// hostnames are looked up once.
func resolveHost(ctx context.Context, host string) (string, error) {
	if net.ParseIP(host) != nil {
		return host, nil
	}
	ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
	if err != nil {
		return "", fmt.Errorf("resolve %q: %w", host, err)
	}
	if len(ips) == 0 {
		return "", fmt.Errorf("no addresses found for %q", host)
	}
	return ips[0].IP.String(), nil
}
