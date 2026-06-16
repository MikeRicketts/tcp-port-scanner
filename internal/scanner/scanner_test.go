package scanner

import (
	"context"
	"net"
	"testing"
	"time"
)

// listenLoopback starts a TCP listener on a free loopback port and returns its
// port number. The listener is closed when the test ends.
func listenLoopback(t *testing.T) int {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	t.Cleanup(func() { ln.Close() })
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			conn.Close()
		}
	}()
	return ln.Addr().(*net.TCPAddr).Port
}

func TestScan_FindsOpenPort(t *testing.T) {
	openPort := listenLoopback(t)

	opts := Options{
		Host:        "127.0.0.1",
		Ports:       []int{openPort},
		Concurrency: 4,
		Timeout:     500 * time.Millisecond,
	}

	var found []PortResult
	summary, err := Scan(context.Background(), opts, Callbacks{
		OnOpen: func(p PortResult) { found = append(found, p) },
	})
	if err != nil {
		t.Fatalf("Scan error: %v", err)
	}
	if summary.Open != 1 {
		t.Errorf("Open = %d, want 1", summary.Open)
	}
	if len(found) != 1 || found[0].Port != openPort {
		t.Errorf("OnOpen got %v, want one result for port %d", found, openPort)
	}
	if found[0].Status != StatusOpen {
		t.Errorf("status = %q, want open", found[0].Status)
	}
}

func TestScan_ClosedPort(t *testing.T) {
	// Grab a port, then close it so connections are refused.
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	closedPort := ln.Addr().(*net.TCPAddr).Port
	ln.Close()

	opts := Options{
		Host:        "127.0.0.1",
		Ports:       []int{closedPort},
		Concurrency: 1,
		Timeout:     500 * time.Millisecond,
	}
	summary, err := Scan(context.Background(), opts, Callbacks{})
	if err != nil {
		t.Fatalf("Scan error: %v", err)
	}
	if summary.Open != 0 {
		t.Errorf("Open = %d, want 0", summary.Open)
	}
	if summary.Closed+summary.Filtered != 1 {
		t.Errorf("expected the port to be closed/filtered, got summary %+v", summary)
	}
}

func TestScan_ProgressReachesTotal(t *testing.T) {
	ports, _ := ParsePorts("1-20")
	opts := Options{Host: "127.0.0.1", Ports: ports, Concurrency: 8, Timeout: 100 * time.Millisecond}

	var lastDone, lastTotal int
	_, err := Scan(context.Background(), opts, Callbacks{
		OnProgress: func(done, total int) { lastDone, lastTotal = done, total },
	})
	if err != nil {
		t.Fatalf("Scan error: %v", err)
	}
	if lastDone != len(ports) || lastTotal != len(ports) {
		t.Errorf("final progress = %d/%d, want %d/%d", lastDone, lastTotal, len(ports), len(ports))
	}
}

func TestScan_CanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // canceled before the scan starts

	ports, _ := ParsePorts("1-1000")
	opts := Options{Host: "127.0.0.1", Ports: ports, Concurrency: 8, Timeout: time.Second}

	_, err := Scan(ctx, opts, Callbacks{})
	if err == nil {
		t.Error("expected error from canceled context, got nil")
	}
}

func TestScan_NoPorts(t *testing.T) {
	_, err := Scan(context.Background(), Options{Host: "127.0.0.1"}, Callbacks{})
	if err == nil {
		t.Error("expected error for empty port list")
	}
}
