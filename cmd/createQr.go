package cmd

import (
	"errors"
	"fmt"
	"os"

	"Qr-Code-Generator-CLI/generator"

	"github.com/spf13/cobra"
)

var githubQrCommand = &cobra.Command{
	Use:   "qr-link [link]",
	Short: "Generate QR code for a given link",
	Long:  `Generate a QR code for the provided link`,
	Args:  cobra.ExactArgs(1),
	RunE:  generateQr,
}

func generateQr(cmd *cobra.Command, args []string) error {
	link := args[0]
	png, err := generator.GenerateQrPng(link)
	if err != nil {
		return fmt.Errorf("failed to generate QR code: %w", err)
	}

	err = saveQrToFile(png, "qr.png")
	return err
}

func saveQrToFile(png []byte, filename string) error {
	file, err := os.OpenFile(filename, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		if errors.Is(err, os.ErrExist) {
			return fmt.Errorf("file %q already exists (use --force to overwrite)", filename)
		}
		return fmt.Errorf("failed to create QR code file: %w", err)
	}

	// Capture any error from Close() when flushing writes to disk
	defer func() {
		if closeErr := file.Close(); closeErr != nil && err == nil {
			err = fmt.Errorf("failed to close QR code file: %w", closeErr)
		}
	}()

	if _, err := file.Write(png); err != nil {
		return fmt.Errorf("failed to write QR code to file: %w", err)
	}

	return nil
}

func init() {
	rootCmd.AddCommand(githubQrCommand)
}
