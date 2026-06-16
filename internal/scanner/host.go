package scanner

import (
	"fmt"
	"net"
	"strings"
)

// maxHostLen is the maximum length of a DNS name (RFC 1035).
const maxHostLen = 253

// ValidateHost checks that h is a syntactically valid IP or hostname (including
// single-label names like "localhost"). It does no network I/O; resolution
// happens later, in Scan.
func ValidateHost(h string) error {
	h = strings.TrimSpace(h)
	if h == "" {
		return fmt.Errorf("host is required")
	}
	if net.ParseIP(h) != nil || isHostname(h) {
		return nil
	}
	return fmt.Errorf("invalid host %q: not an IP address or hostname", h)
}

func isHostname(h string) bool {
	if len(h) > maxHostLen {
		return false
	}
	h = strings.TrimSuffix(h, ".") // tolerate trailing root dot
	if h == "" {
		return false
	}
	for _, label := range strings.Split(h, ".") {
		if !isLabel(label) {
			return false
		}
	}
	return true
}

// isLabel reports whether label is a valid DNS label: 1-63 chars of letters,
// digits, hyphens, or underscores (for service names like Docker), not starting
// or ending with a hyphen.
func isLabel(label string) bool {
	if len(label) == 0 || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
		return false
	}
	for _, r := range label {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_':
		default:
			return false
		}
	}
	return true
}
