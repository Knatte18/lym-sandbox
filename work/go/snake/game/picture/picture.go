// Package picture saves an image as a new PNG file and never replaces a file that exists.
package picture

import (
	"errors"
	"fmt"
	"image"
	"image/png"
	"io/fs"
	"os"
)

// CheckUnused returns an error unless path is free for a new file.
func CheckUnused(path string) error {
	_, err := os.Lstat(path)
	if err == nil {
		return fmt.Errorf("%s: %w", path, fs.ErrExist)
	}
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}

// Save writes img to a new PNG file at path, and leaves no file there when it returns an error of its own writing.
// A file that already has that name is left as it is.
func Save(path string, img image.Image) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return fmt.Errorf("save the picture: %w", err)
	}
	if err := errors.Join(png.Encode(file, img), file.Close()); err != nil {
		return errors.Join(fmt.Errorf("save the picture %s: %w", path, err), os.Remove(path))
	}
	return nil
}
