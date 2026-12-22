package generator

import (
	"image/color"
	"testing"

	"github.com/piglig/go-qr/v2"
	"github.com/piglig/go-qr/v2/payload"
	"github.com/stretchr/testify/require"
)

func TestQrLinkGenerator(t *testing.T) {
	g := QrLinkGenerator{Url: "https://example.com"}

	png, err := g.GenerateQrPng(
		color.RGBA{R: 12, G: 34, B: 56, A: 255},
		qr.ModuleRounded,
		qr.FinderCircle,
	)
	require.NoError(t, err)
	require.Greater(t, len(png), 8)
	require.Equal(t, "\x89PNG\r\n\x1a\n", string(png[:8]))

	code, err := g.GenerateQrUnicode()
	require.NoError(t, err)
	require.NotNil(t, code)
}

func TestQrWifiGenerator(t *testing.T) {
	g := QrWifiGenerator{
		Ssid:     "Test Network",
		Password: "secret",
		Auth:     payload.WPA,
	}

	png, err := g.GenerateQrPng(
		color.RGBA{R: 0, G: 0, B: 0, A: 255},
		qr.ModuleSquare,
		qr.FinderSquare,
	)
	require.NoError(t, err)
	require.Greater(t, len(png), 8)

	code, err := g.GenerateQrUnicode()
	require.NoError(t, err)
	require.NotNil(t, code)
}

func TestParseAuth(t *testing.T) {
	tests := []struct {
		input string
		want  payload.WiFiAuth
	}{
		{"wpa", payload.WPA},
		{"WPA", payload.WPA},
		{" wep ", payload.WEP},
		{"nopass", payload.NoPass},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got, err := ParseAuth(tt.input)
			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestParseAuthRejectsInvalidValue(t *testing.T) {
	got, err := ParseAuth("invalid")
	require.ErrorContains(t, err, "invalid authentication type")
	require.Equal(t, payload.NoPass, got)
}
