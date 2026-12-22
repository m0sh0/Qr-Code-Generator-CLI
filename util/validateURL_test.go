package util

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestIsValidWebURL(t *testing.T) {
	tests := []struct {
		name string
		url  string
		want bool
	}{
		{"http URL", "http://example.com", true},
		{"https URL", "https://example.com/path?q=qr", true},
		{"localhost rejected", "http://localhost", false},
		{"relative path rejected", "/relative/path", false},
		{"unsupported scheme rejected", "ftp://example.com", false},
		{"missing host rejected", "https:///missing-host", false},
		{"malformed URL rejected", "://bad", false},
		{"empty URL rejected", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, IsValidWebURL(tt.url))
		})
	}
}
