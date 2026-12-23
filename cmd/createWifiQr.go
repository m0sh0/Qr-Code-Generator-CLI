package cmd

import (
	"Qr-Code-Generator-CLI/generator"
	"Qr-Code-Generator-CLI/util"
	"fmt"

	"github.com/spf13/cobra"
)

var qrWifiOptions outputOptions

var qrWifiCommand = &cobra.Command{
	Use:   "qr-wifi [ssid] [password] [auth]",
	Short: "Generate QR code for a given Wi-Fi network",
	Long: `Generate a QR code for the provided Wi-Fi network credentials
supported formats are 'png' and 'unicode'. Authentication types are 'wpa', 'wep', and 'nopass'`,
	Example: `###Create a QR code in PNG format with a custom file name
qr-wifi MyNetwork password WPA

###Create a QR code in Unicode format
qr-wifi MyNetwork password WPA --format unicode`,
	Args: cobra.ExactArgs(3),
	RunE: generateWifiQr,
}

func generateWifiQr(cmd *cobra.Command, args []string) error {
	if qrWifiOptions.format != "" && qrWifiOptions.format != "png" && qrWifiOptions.format != "unicode" {
		return fmt.Errorf(util.ErrInvalidFormat)
	}

	auth, err := generator.ParseAuth(args[2])
	if err != nil {
		return fmt.Errorf(util.ErrInvalidAuth+": %w", err)
	}

	generator := generator.QrWifiGenerator{
		Ssid:     args[0],
		Password: args[1],
		Auth:     auth,
	}

	if qrWifiOptions.format == "unicode" {
		unicode, err := generator.GenerateQrUnicode()
		if err != nil {
			return fmt.Errorf(util.FailedToGenerateQr+": %w", err)
		}
		fmt.Println(unicode)
		return nil
	}

	foreground, err := util.ParseColorHex(qrWifiOptions.foregroundColor)
	if err != nil {
		return fmt.Errorf("invalid style: %w", err)
	}

	ringColor, err := util.ParseColorHex(qrWifiOptions.finderRingColor)
	if err != nil {
		return fmt.Errorf("invalid hex ringColor hex: %w", err)
	}

	centerColor, err := util.ParseColorHex(qrWifiOptions.finderCenterColor)
	if err != nil {
		return fmt.Errorf("invalid hex centerColor hex: %w", err)
	}

	moduleShape, err := util.ParseModuleShape(qrWifiOptions.moduleShape)
	if err != nil {
		return fmt.Errorf("invalid module shape: %w", err)
	}

	finderShape, err := util.ParseFinderShape(qrWifiOptions.finderShape)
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

	return outputFile(png, qrWifiOptions)
}

func init() {
	qrWifiOptions.addFlags(qrWifiCommand)
	rootCmd.AddCommand(qrWifiCommand)
}
