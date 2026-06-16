// Package web serves the interactive port-scanner UI and a small SSE API.
package web

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/MikeRicketts/tcp-port-scanner/internal/scanner"
)

//go:embed assets
var assetsFS embed.FS

// Config controls the web server.
type Config struct {
	Addr string // listen address, e.g. "127.0.0.1:8080"
}

// Serve starts the web server and blocks until ctx is canceled, then shuts
// down gracefully.
func Serve(ctx context.Context, cfg Config) error {
	if cfg.Addr == "" {
		cfg.Addr = "127.0.0.1:8080"
	}
	static, err := fs.Sub(assetsFS, "assets")
	if err != nil {
		return fmt.Errorf("load embedded assets: %w", err)
	}

	mux := http.NewServeMux()
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.FS(static))))
	mux.HandleFunc("/", indexHandler(static))
	mux.HandleFunc("/api/scan", scanHandler)

	server := &http.Server{
		Addr:              cfg.Addr,
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       120 * time.Second,
		// No WriteTimeout: the SSE scan stream is intentionally long-lived.
	}

	errCh := make(chan error, 1)
	go func() {
		log.Printf("port scanner listening on http://%s", cfg.Addr)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
	}

	log.Println("shutting down...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return server.Shutdown(shutdownCtx)
}

func indexHandler(static fs.FS) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		data, err := fs.ReadFile(static, "index.html")
		if err != nil {
			http.Error(w, "index not found", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(data)
	}
}

// scanHandler streams scan results over Server-Sent Events. Streaming sidesteps
// HTTP write timeouts for long scans and gives the UI real-time progress.
func scanHandler(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")

	opts, err := parseScanQuery(r)
	if err != nil {
		writeEvent(w, flusher, "error", map[string]string{"message": err.Error()})
		return
	}

	var lastProgress time.Time
	summary, scanErr := scanner.Scan(r.Context(), opts, scanner.Callbacks{
		OnOpen: func(p scanner.PortResult) { writeEvent(w, flusher, "open", p) },
		OnProgress: func(done, total int) {
			now := time.Now()
			if done != total && now.Sub(lastProgress) < 150*time.Millisecond {
				return
			}
			lastProgress = now
			writeEvent(w, flusher, "progress", map[string]int{"done": done, "total": total})
		},
	})
	if scanErr != nil {
		writeEvent(w, flusher, "error", map[string]string{"message": scanErr.Error()})
		return
	}
	writeEvent(w, flusher, "done", summary)
}

func parseScanQuery(r *http.Request) (scanner.Options, error) {
	q := r.URL.Query()
	host := q.Get("host")
	if err := scanner.ValidateHost(host); err != nil {
		return scanner.Options{}, err
	}
	ports, err := portsFromQuery(r)
	if err != nil {
		return scanner.Options{}, err
	}
	return scanner.Options{
		Host:        host,
		Ports:       ports,
		Concurrency: atoiDefault(q.Get("concurrent"), scanner.DefaultConcurrency),
		Timeout:     time.Duration(atoiDefault(q.Get("timeout"), int(scanner.DefaultTimeout.Milliseconds()))) * time.Millisecond,
		Banner:      q.Get("banner") == "1" || q.Get("banner") == "true",
	}, nil
}

func portsFromQuery(r *http.Request) ([]int, error) {
	q := r.URL.Query()
	switch {
	case q.Get("top") == "1" || q.Get("top") == "true":
		return scanner.TopPorts(), nil
	case q.Get("ports") != "":
		return scanner.ParsePorts(q.Get("ports"))
	default:
		start := atoiDefault(q.Get("start"), 1)
		end := atoiDefault(q.Get("end"), 1024)
		return scanner.ParsePorts(fmt.Sprintf("%d-%d", start, end))
	}
}

// writeEvent writes a single SSE event with a JSON-encoded payload.
func writeEvent(w http.ResponseWriter, flusher http.Flusher, event string, payload any) {
	data, err := json.Marshal(payload)
	if err != nil {
		return
	}
	fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, data)
	flusher.Flush()
}

func atoiDefault(s string, def int) int {
	if n, err := strconv.Atoi(s); err == nil && s != "" {
		return n
	}
	return def
}
