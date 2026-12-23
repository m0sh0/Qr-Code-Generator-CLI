package cmd

import (
	"fmt"

	"Qr-Code-Generator-CLI/generator"
	"Qr-Code-Generator-CLI/util"

	"github.com/spf13/cobra"
)

var qrLinkOptions outputOptions

var qrLinkCommand = &cobra.Command{
	Use:   "qr-link [link]",
	Short: "Generate QR code for a given link",
	Long: `Generate a QR code for the provided link
			supported formats are 'png' and 'unicode'`,
	Example: `###Create a QR code in PNG format with a custom file name
qr-link https://example.com --format png --file-name example.png

###Create a QR code in Unicode format
qr-link https://example.com --format unicode`,
	Args: cobra.ExactArgs(1),
	RunE: generateLinkQr,
}

func generateLinkQr(cmd *cobra.Command, args []string) error {
	if qrLinkOptions.format != "" && qrLinkOptions.format != "png" && qrLinkOptions.format != "unicode" {
		return fmt.Errorf(util.ErrInvalidFormat)
	}

	url := args[0]
	isValidUrl := util.IsValidWebURL(url)
	if !isValidUrl {
		return fmt.Errorf(util.ErrInvalidUrl)
	}

	generator := generator.QrLinkGenerator{Url: url}

	if qrLinkOptions.format == "unicode" {
		unicode, err := generator.GenerateQrUnicode()
		if err != nil {
			return fmt.Errorf(util.FailedToGenerateQr+": %w", err)
		}
		fmt.Println(unicode)
		return nil
	}
	foreground, err := util.ParseColorHex(qrLinkOptions.foregroundColor)
	if err != nil {
		return fmt.Errorf("invalid style: %w", err)
	}

	ringColor, err := util.ParseColorHex(qrLinkOptions.finderRingColor)
	if err != nil {
		return fmt.Errorf("invalid hex ringColor hex: %w", err)
	}

	centerColor, err := util.ParseColorHex(qrLinkOptions.finderCenterColor)
	if err != nil {
		return fmt.Errorf("invalid hex centerColor hex: %w", err)
	}

	moduleShape, err := util.ParseModuleShape(qrLinkOptions.moduleShape)
	if err != nil {
		return fmt.Errorf("invalid module shape: %w", err)
	}

	finderShape, err := util.ParseFinderShape(qrLinkOptions.finderShape)
	if err != nil {
		return fmt.Errorf("invalid finder shape: %w", err)
	}

	png, err := generator.GenerateQrPng(
		foreground,
		ringColor,
		centerColor,
		moduleShape,
		finderShape,
	)

	if err != nil {
		return fmt.Errorf(util.FailedToGenerateQr+": %w", err)
	}

	return outputFile(png, qrLinkOptions)
}
func init() {
	qrLinkOptions.addFlags(qrLinkCommand)
	rootCmd.AddCommand(qrLinkCommand)
}
