package main

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/MikeRicketts/tcp-port-scanner/internal/scanner"
)

func writeOutput(w io.Writer, format string, s scanner.Summary, open []scanner.PortResult) error {
	if format == "json" {
		return writeJSON(w, s, open)
	}
	return writeText(w, s, open)
}

func writeJSON(w io.Writer, s scanner.Summary, open []scanner.PortResult) error {
	if open == nil {
		open = []scanner.PortResult{}
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(struct {
		scanner.Summary
		OpenPorts []scanner.PortResult `json:"open_ports"`
	}{s, open})
}

func writeText(w io.Writer, s scanner.Summary, open []scanner.PortResult) error {
	fmt.Fprintf(w, "\nScan results for %s\n", s.Target)
	fmt.Fprintf(w, "Scanned %d ports in %.2fs — %d open, %d closed, %d filtered\n\n",
		s.Total, s.Seconds, s.Open, s.Closed, s.Filtered)
	if len(open) == 0 {
		fmt.Fprintln(w, "No open ports found.")
		return nil
	}

	hasBanner := false
	for _, p := range open {
		if p.Banner != "" {
			hasBanner = true
			break
		}
	}
	if hasBanner {
		fmt.Fprintf(w, "%-8s %-14s %s\n", "PORT", "SERVICE", "BANNER")
		for _, p := range open {
			fmt.Fprintf(w, "%-8d %-14s %s\n", p.Port, p.Service, p.Banner)
		}
	} else {
		fmt.Fprintf(w, "%-8s %s\n", "PORT", "SERVICE")
		for _, p := range open {
			fmt.Fprintf(w, "%-8d %s\n", p.Port, p.Service)
		}
	}
	return nil
}
