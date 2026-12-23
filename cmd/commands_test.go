package cmd

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGenerateLinkRejectsRelativeURL(t *testing.T) {
	oldOptions := qrLinkOptions
	qrLinkOptions = validLinkOutputOptions(filepath.Join(t.TempDir(), "qr.png"))
	t.Cleanup(func() { qrLinkOptions = oldOptions })

	err := generateLinkQr(nil, []string{"/relative/path"})
	if err == nil {
		t.Error("generateLinkQr() error = nil, want relative URL to be rejected")
	}
	require.NoFileExists(t, qrLinkOptions.fileName)
}

func TestGenerateLinkRejectsUnsupportedFormat(t *testing.T) {
	oldOptions := qrLinkOptions
	qrLinkOptions = validLinkOutputOptions(filepath.Join(t.TempDir(), "qr.png"))
	qrLinkOptions.format = "jpeg"
	t.Cleanup(func() { qrLinkOptions = oldOptions })

	require.Error(t, generateLinkQr(nil, []string{"https://example.com"}))
}

func TestGenerateLinkWritesPNG(t *testing.T) {
	oldOptions := qrLinkOptions
	target := filepath.Join(t.TempDir(), "link.png")
	qrLinkOptions = validLinkOutputOptions(target)
	t.Cleanup(func() { qrLinkOptions = oldOptions })

	require.NoError(t, generateLinkQr(nil, []string{"https://example.com"}))

	data, err := os.ReadFile(target)
	require.NoError(t, err)
	require.GreaterOrEqual(t, len(data), 8)
	require.Equal(t, "\x89PNG\r\n\x1a\n", string(data[:8]))
}

func TestGenerateWifiRejectsInvalidAuth(t *testing.T) {
	oldOptions := qrWifiOptions
	qrWifiOptions = validWifiOutputOptions(filepath.Join(t.TempDir(), "wifi.png"))
	t.Cleanup(func() { qrWifiOptions = oldOptions })

	require.Error(t, generateWifiQr(nil, []string{"network", "password", "invalid"}))
}

func TestGenerateWifiRejectsUnsupportedFormat(t *testing.T) {
	oldOptions := qrWifiOptions
	qrWifiOptions = validWifiOutputOptions(filepath.Join(t.TempDir(), "wifi.png"))
	qrWifiOptions.format = "jpeg"
	t.Cleanup(func() { qrWifiOptions = oldOptions })

	require.Error(t, generateWifiQr(nil, []string{"network", "password", "wpa"}))
}

func TestGenerateWifiWritesPNG(t *testing.T) {
	oldOptions := qrWifiOptions
	target := filepath.Join(t.TempDir(), "wifi.png")
	qrWifiOptions = validWifiOutputOptions(target)
	t.Cleanup(func() { qrWifiOptions = oldOptions })

	require.NoError(t, generateWifiQr(nil, []string{"network", "password", "wpa"}))

	data, err := os.ReadFile(target)
	require.NoError(t, err)
	require.GreaterOrEqual(t, len(data), 8)
	require.Equal(t, "\x89PNG\r\n\x1a\n", string(data[:8]))
}

func validLinkOutputOptions(fileName string) outputOptions {
	return outputOptions{
		format:            "png",
		fileName:          fileName,
		foregroundColor:   "#000000",
		finderRingColor:   "#ff0000",
		finderCenterColor: "#00ff00",
		moduleShape:       "square",
		finderShape:       "square",
	}
}

func validWifiOutputOptions(fileName string) outputOptions {
	return validLinkOutputOptions(fileName)
}
