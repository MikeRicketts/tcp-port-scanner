package scanner

import "testing"

func TestValidateHost(t *testing.T) {
	tests := []struct {
		host    string
		wantErr bool
	}{
		{"192.168.1.1", false},
		{"127.0.0.1", false},
		{"::1", false},
		{"localhost", false},
		{"nas", false},
		{"example.com", false},
		{"api.example.co.uk", false},
		{"my_service", false},
		{"example.com.", false},
		{"", true},
		{"   ", true},
		{"-bad.com", true},
		{"bad-.com", true},
		{"bad host", true},
		{"ex@mple.com", true},
		{"a..b", true},
	}
	for _, tt := range tests {
		if err := ValidateHost(tt.host); (err != nil) != tt.wantErr {
			t.Errorf("ValidateHost(%q) error = %v, wantErr %v", tt.host, err, tt.wantErr)
		}
	}
}
