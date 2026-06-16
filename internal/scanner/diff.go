package scanner

import "sort"

// Transition describes how a port's state changed between two scans.
type Transition string

const (
	Opened Transition = "opened" // was not open before, now open
	Closed Transition = "closed" // was open before, now not open
)

// Change is a single port-state transition between two scans.
type Change struct {
	Port       int        `json:"port"`
	Service    string     `json:"service,omitempty"`
	Transition Transition `json:"transition"`
}

// DiffOpen compares two lists of open ports and returns the transitions from
// prev to curr, sorted by port. A port present only in curr is Opened; a port
// present only in prev is Closed.
func DiffOpen(prev, curr []PortResult) []Change {
	prevSet := make(map[int]struct{}, len(prev))
	for _, p := range prev {
		prevSet[p.Port] = struct{}{}
	}
	currSet := make(map[int]PortResult, len(curr))
	for _, p := range curr {
		currSet[p.Port] = p
	}

	var changes []Change
	for _, p := range curr {
		if _, ok := prevSet[p.Port]; !ok {
			changes = append(changes, Change{p.Port, p.Service, Opened})
		}
	}
	for _, p := range prev {
		if _, ok := currSet[p.Port]; !ok {
			changes = append(changes, Change{p.Port, ServiceName(p.Port), Closed})
		}
	}
	sort.Slice(changes, func(i, j int) bool { return changes[i].Port < changes[j].Port })
	return changes
}
