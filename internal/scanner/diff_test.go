package scanner

import (
	"reflect"
	"testing"
)

func TestDiffOpen(t *testing.T) {
	open := func(ports ...int) []PortResult {
		var r []PortResult
		for _, p := range ports {
			r = append(r, PortResult{Port: p, Status: StatusOpen, Service: ServiceName(p)})
		}
		return r
	}

	tests := []struct {
		name       string
		prev, curr []PortResult
		want       []Change
	}{
		{"no change", open(22, 80), open(22, 80), nil},
		{"one opened", open(22), open(22, 443), []Change{{443, "https", Opened}}},
		{"one closed", open(22, 443), open(22), []Change{{443, "https", Closed}}},
		{
			"open and close, sorted by port",
			open(22, 443),
			open(22, 80),
			[]Change{{80, "http", Opened}, {443, "https", Closed}},
		},
		{"from empty baseline", nil, open(22), []Change{{22, "ssh", Opened}}},
		{"all closed", open(22, 80), nil, []Change{{22, "ssh", Closed}, {80, "http", Closed}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := DiffOpen(tt.prev, tt.curr)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("DiffOpen() = %v, want %v", got, tt.want)
			}
		})
	}
}
