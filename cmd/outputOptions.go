package cmd

import (
	"path/filepath"

	"github.com/spf13/cobra"
)

type outputOptions struct {
	force             bool
	format            string
	fileName          string
	outputDir         string
	moduleShape       string
	finderShape       string
	foregroundColor   string
	finderRingColor   string
	finderCenterColor string
}

func (o *outputOptions) addFlags(cmd *cobra.Command) {
	cmd.Flags().StringVar(&o.format, "format", "png", "Output format (png or unicode)")
	cmd.Flags().StringVarP(&o.fileName, "file-name", "n", "qr.png", "Output file name")
	cmd.Flags().StringVarP(&o.outputDir, "output-dir", "o", "", "Output directory")
	cmd.MarkFlagRequired("output-dir")
	cmd.Flags().BoolVarP(&o.force, "force", "f", false, "Overwrite existing file")
	cmd.Flags().StringVar(&o.foregroundColor, "foreground-color", "#000000", "Foreground color in #RRGGBB format")
	cmd.Flags().StringVar(&o.finderRingColor, "finder-ring-color", "#000000", "Finder ring color in #RRGGBB format")
	cmd.Flags().StringVar(&o.finderCenterColor, "finder-circle-color", "#000000", "Finder circle color in #RRGGBB format")
	cmd.Flags().StringVar(&o.moduleShape, "module-shape", "square", "The shape of the code's modules (square, dot, rounded). Default shape is square")
	cmd.Flags().StringVar(&o.finderShape, "finder-shape", "square", "The shape of the code's finders (square, rounded, circle). Default shape is square")
}

func (o outputOptions) targetPath() string {
	if o.outputDir == "" {
		return o.fileName
	}
	return filepath.Join(o.outputDir, o.fileName)
}
