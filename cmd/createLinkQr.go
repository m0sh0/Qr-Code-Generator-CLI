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
	foreground, err := util.ParseStyle(
		qrLinkOptions.red,
		qrLinkOptions.green,
		qrLinkOptions.blue,
	)
	if err != nil {
		return fmt.Errorf("invalid style: %w", err)
	}

	png, err := generator.GenerateQrPng(foreground)
	if err != nil {
		return fmt.Errorf(util.FailedToGenerateQr+": %w", err)
	}

	return outputFile(png, qrLinkOptions)
}
func init() {
	qrLinkOptions.addFlags(qrLinkCommand)
	rootCmd.AddCommand(qrLinkCommand)
}
