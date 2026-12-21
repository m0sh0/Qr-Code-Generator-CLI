package cmd

import (
	"path/filepath"

	"github.com/spf13/cobra"
)

type outputOptions struct {
	force     bool
	format    string
	fileName  string
	outputDir string
	red       string
	green     string
	blue      string
}

func (o *outputOptions) addFlags(cmd *cobra.Command) {
	cmd.Flags().StringVar(&o.format, "format", "png", "Output format (png or unicode)")
	cmd.Flags().StringVarP(&o.fileName, "file-name", "n", "qr.png", "Output file name")
	cmd.Flags().StringVarP(&o.outputDir, "output-dir", "o", "", "Output directory")
	cmd.MarkFlagRequired("output-dir")
	cmd.Flags().BoolVarP(&o.force, "force", "f", false, "Overwrite existing file")
	cmd.Flags().StringVar(&o.red, "red", "0", "Red channel (0-255)")
	cmd.Flags().StringVar(&o.green, "green", "0", "Green channel (0-255)")
	cmd.Flags().StringVar(&o.blue, "blue", "0", "Blue channel (0-255)")
}

func (o outputOptions) targetPath() string {
	if o.outputDir == "" {
		return o.fileName
	}
	return filepath.Join(o.outputDir, o.fileName)
}
