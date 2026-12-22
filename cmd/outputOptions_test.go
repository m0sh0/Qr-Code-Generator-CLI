package cmd

import (
	"path/filepath"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
)

func TestOutputOptionsTargetPath(t *testing.T) {
	tests := []struct {
		name string
		opts outputOptions
		want string
	}{
		{
			name: "without output directory",
			opts: outputOptions{fileName: "qr.png"},
			want: "qr.png",
		},
		{
			name: "with output directory",
			opts: outputOptions{fileName: "qr.png", outputDir: filepath.Join("exports", "codes")},
			want: filepath.Join("exports", "codes", "qr.png"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, tt.opts.targetPath())
		})
	}
}

func TestOutputOptionsAddFlags(t *testing.T) {
	var opts outputOptions
	cmd := &cobra.Command{Use: "test"}
	opts.addFlags(cmd)

	require.Equal(t, "png", opts.format)
	require.Equal(t, "qr.png", opts.fileName)
	require.Empty(t, opts.outputDir)
	require.False(t, opts.force)
	require.Equal(t, "0", opts.red)
	require.Equal(t, "0", opts.green)
	require.Equal(t, "0", opts.blue)
	require.Equal(t, "square", opts.moduleShape)
	require.Equal(t, "square", opts.finderShape)

	for name, value := range map[string]string{
		"format":     "unicode",
		"file-name":  "custom.png",
		"output-dir": "out",
		"force":      "true",
	} {
		require.NoError(t, cmd.Flags().Set(name, value), "setting --%s", name)
	}

	require.Equal(t, outputOptions{
		format:      "unicode",
		fileName:    "custom.png",
		outputDir:   "out",
		force:       true,
		red:         "0",
		green:       "0",
		blue:        "0",
		moduleShape: "square",
		finderShape: "square",
	}, opts)
}
