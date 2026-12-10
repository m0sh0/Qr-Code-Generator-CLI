package cmd

import (
	"path/filepath"

	"github.com/spf13/cobra"
)

type outputOptions struct {
	format    string
	fileName  string
	outputDir string
	force     bool
}

func (o *outputOptions) addFlags(cmd *cobra.Command) {
	cmd.Flags().StringVar(&o.format, "format", "png", "Output format (png or unicode)")
	cmd.Flags().StringVarP(&o.fileName, "file-name", "n", "qr.png", "Output file name")
	cmd.Flags().StringVarP(&o.outputDir, "output-dir", "o", "", "Output directory")
	cmd.Flags().BoolVarP(&o.force, "force", "f", false, "Overwrite existing file")
}

func (o outputOptions) targetPath() string {
	if o.outputDir == "" {
		return o.fileName
	}
	return filepath.Join(o.outputDir, o.fileName)
}
