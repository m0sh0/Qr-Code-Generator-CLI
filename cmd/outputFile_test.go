package cmd

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestOutputFileCreatesFile(t *testing.T) {
	dir := t.TempDir()
	data := []byte("qr image bytes")
	opts := outputOptions{
		fileName:  "qr.png",
		outputDir: dir,
	}

	require.NoError(t, outputFile(data, opts))

	got, err := os.ReadFile(filepath.Join(dir, "qr.png"))
	require.NoError(t, err)
	require.Equal(t, data, got)
}

func TestOutputFileDoesNotOverwriteWithoutForce(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "qr.png")
	original := []byte("original")
	require.NoError(t, os.WriteFile(target, original, 0o644))

	err := outputFile([]byte("replacement"), outputOptions{
		fileName:  "qr.png",
		outputDir: dir,
	})
	require.ErrorContains(t, err, "already exists")

	got, err := os.ReadFile(target)
	require.NoError(t, err)
	require.Equal(t, original, got)
}

func TestOutputFileOverwritesWithForce(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "qr.png")
	require.NoError(t, os.WriteFile(target, []byte("original"), 0o644))

	replacement := []byte("replacement")
	err := outputFile(replacement, outputOptions{
		fileName:  "qr.png",
		outputDir: dir,
		force:     true,
	})
	require.NoError(t, err)

	got, err := os.ReadFile(target)
	require.NoError(t, err)
	require.Equal(t, replacement, got)
}

func TestOutputFileReportsMissingOutputDirectory(t *testing.T) {
	target := filepath.Join(t.TempDir(), "missing", "qr.png")
	err := outputFile([]byte("data"), outputOptions{fileName: target})
	require.Error(t, err)
	_, statErr := os.Stat(target)
	require.ErrorIs(t, statErr, os.ErrNotExist)
}

func TestOutputFileAllowsEmptyData(t *testing.T) {
	target := filepath.Join(t.TempDir(), "empty.png")
	require.NoError(t, outputFile(nil, outputOptions{fileName: target}))

	info, err := os.Stat(target)
	require.NoError(t, err)
	require.Zero(t, info.Size())
}
