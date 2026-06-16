package scanner

import (
	"reflect"
	"testing"
)

func TestParsePorts(t *testing.T) {
	tests := []struct {
		name    string
		spec    string
		want    []int
		wantErr bool
	}{
		{"single", "80", []int{80}, false},
		{"list", "22,80,443", []int{22, 80, 443}, false},
		{"range", "1-5", []int{1, 2, 3, 4, 5}, false},
		{"mixed", "80,22,8000-8002", []int{22, 80, 8000, 8001, 8002}, false},
		{"dedupe and sort", "443,80,443,80", []int{80, 443}, false},
		{"whitespace", " 22 , 80 ", []int{22, 80}, false},
		{"overlapping ranges", "1-3,2-4", []int{1, 2, 3, 4}, false},
		{"empty", "", nil, true},
		{"zero port", "0", nil, true},
		{"too high", "70000", nil, true},
		{"reversed range", "100-1", nil, true},
		{"non-numeric", "http", nil, true},
		{"bad range bound", "1-x", nil, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParsePorts(tt.spec)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ParsePorts(%q) error = %v, wantErr %v", tt.spec, err, tt.wantErr)
			}
			if !tt.wantErr && !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ParsePorts(%q) = %v, want %v", tt.spec, got, tt.want)
			}
		})
	}
}

func TestServiceName(t *testing.T) {
	if got := ServiceName(22); got != "ssh" {
		t.Errorf("ServiceName(22) = %q, want ssh", got)
	}
	if got := ServiceName(64999); got != "unknown" {
		t.Errorf("ServiceName(64999) = %q, want unknown", got)
	}
}

func TestTopPortsSortedAndCopied(t *testing.T) {
	a := TopPorts()
	if len(a) == 0 {
		t.Fatal("TopPorts returned empty")
	}
	for i := 1; i < len(a); i++ {
		if a[i] < a[i-1] {
			t.Fatalf("TopPorts not sorted at %d", i)
		}
	}
	a[0] = -1 // mutate the copy
	if TopPorts()[0] == -1 {
		t.Error("TopPorts returned a shared slice; mutation leaked")
	}
}
