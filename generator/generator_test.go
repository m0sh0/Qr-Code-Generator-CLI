package generator

import (
	"bytes"
	"image/color"
	"image/png"
	"testing"

	"github.com/piglig/go-qr/v2"
	"github.com/piglig/go-qr/v2/payload"
	"github.com/stretchr/testify/require"
)

func TestQrLinkGenerator(t *testing.T) {
	g := QrLinkGenerator{Url: "https://example.com"}
	foreground := color.RGBA{R: 12, G: 34, B: 56, A: 255}
	ringColor := color.RGBA{R: 200, G: 20, B: 20, A: 255}
	centerColor := color.RGBA{R: 20, G: 200, B: 20, A: 255}

	png, err := g.GenerateQrPng(
		foreground,
		ringColor,
		centerColor,
		qr.ModuleRounded,
		qr.FinderCircle,
	)
	require.NoError(t, err)
	require.Greater(t, len(png), 8)
	require.Equal(t, "\x89PNG\r\n\x1a\n", string(png[:8]))
	requirePNGContainsColors(t, png, foreground, ringColor, centerColor)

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
	foreground := color.RGBA{R: 10, G: 20, B: 30, A: 255}
	ringColor := color.RGBA{R: 210, G: 30, B: 30, A: 255}
	centerColor := color.RGBA{R: 30, G: 210, B: 30, A: 255}

	png, err := g.GenerateQrPng(
		foreground,
		ringColor,
		centerColor,
		qr.ModuleSquare,
		qr.FinderSquare,
	)
	require.NoError(t, err)
	require.Greater(t, len(png), 8)
	requirePNGContainsColors(t, png, foreground, ringColor, centerColor)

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

func requirePNGContainsColors(t *testing.T, pngData []byte, wantColors ...color.RGBA) {
	t.Helper()

	img, err := png.Decode(bytes.NewReader(pngData))
	require.NoError(t, err)

	found := make([]bool, len(wantColors))
	bounds := img.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			got := color.RGBAModel.Convert(img.At(x, y)).(color.RGBA)
			for i, want := range wantColors {
				if got == want {
					found[i] = true
				}
			}
		}
	}

	for i, want := range wantColors {
		require.True(t, found[i], "PNG does not contain color %#v", want)
	}
}
