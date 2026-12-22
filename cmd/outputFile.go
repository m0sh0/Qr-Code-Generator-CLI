package cmd

import (
	"errors"
	"fmt"
	"os"
)

func outputFile(png []byte, options outputOptions) (err error) {
	target := options.targetPath()

	if options.force {
		err := os.WriteFile(target, png, 0o644)
		if err != nil {
			return fmt.Errorf("failed to overwrite file %q: %w", target, err)
		}
		return nil
	}

	file, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		if errors.Is(err, os.ErrExist) {
			return fmt.Errorf("file %q already exists (use '--force' or '-f' to overwrite)", target)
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
