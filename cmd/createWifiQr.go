package cmd

import (
	"Qr-Code-Generator-CLI/generator"
	"Qr-Code-Generator-CLI/util"
	"fmt"

	"github.com/spf13/cobra"
)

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
	if format != "" && format != "png" && format != "unicode" {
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

	if format == "unicode" {
		unicode, err := generator.GenerateQrUnicode()
		if err != nil {
			return fmt.Errorf(util.FailedToGenerateQr+": %w", err)
		}
		fmt.Println(unicode)
		return nil
	}

	png, err := generator.GenerateQrPng()
	if err != nil {
		return fmt.Errorf(util.FailedToGenerateQr+": %w", err)
	}

	err = saveQrToFile(png, fileName)
	return err
}

func init() {
	qrWifiCommand.Flags().StringVarP(&fileName, "file-name", "n", "qr.png", "Output file name for the QR code")
	qrWifiCommand.Flags().StringVar(&format, "format", "png", "Format of the output file(png or unicode)")
	qrWifiCommand.Flags().BoolVarP(&force, "force", "f", false, "Overwrite existing file if it exists")
	rootCmd.AddCommand(qrWifiCommand)
}
