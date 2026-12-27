// Package menuentry installs and removes the desktop menu entry that starts the Snake of one checkout.
//
// The entry is one file, which carries a key that names its checkout.
// A file of the same name without that key is never changed.
package menuentry

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

const (
	fileName = "snake.desktop"
	// checkoutKey marks an entry as one of this project's, and its value is the directory of the game it starts.
	checkoutKey = "X-Knatte18-Snake-Checkout"
)

// ErrForeign means that a file of the entry's name is there and is not one of this project's.
var ErrForeign = errors.New("the file is not a menu entry of this project and is left as it is")

// ErrOtherCheckout means that the entry belongs to another checkout of this project.
var ErrOtherCheckout = errors.New("the menu entry belongs to another checkout and is left as it is")

var (
	// valueEscapes writes a text as a value in a desktop entry.
	valueEscapes = strings.NewReplacer(`\`, `\\`, "\n", `\n`, "\t", `\t`, "\r", `\r`)
	// valueUnescapes reads such a value.
	valueUnescapes = strings.NewReplacer(`\\`, `\`, `\n`, "\n", `\t`, "\t", `\r`, "\r", `\s`, " ")
	// argumentEscapes writes a text inside the double quotes of an argument in the Exec key.
	argumentEscapes = strings.NewReplacer(`\`, `\\`, `"`, `\"`, "`", "\\`", `$`, `\$`, `%`, `%%`)
)

// Install writes the entry for the game whose directory is game, an absolute path, below the data directory data.
// It replaces an entry of any checkout of this project, and returns the entry's path.
func Install(data, game string) (string, error) {
	path := pathIn(data)
	if _, err := readCheckout(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return "", fmt.Errorf("install the menu entry %s: %w", path, err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return "", fmt.Errorf("install the menu entry: %w", err)
	}
	if err := replaceFile(path, content(game)); err != nil {
		return "", fmt.Errorf("install the menu entry: %w", err)
	}
	return path, nil
}

// Uninstall removes the entry that Install wrote for the same data and game, and returns its path.
// When there is none, the error is fs.ErrNotExist.
func Uninstall(data, game string) (string, error) {
	path := pathIn(data)
	checkout, err := readCheckout(path)
	if err == nil && checkout != game {
		err = fmt.Errorf("%w: %s", ErrOtherCheckout, checkout)
	}
	if err != nil {
		return "", fmt.Errorf("remove the menu entry %s: %w", path, err)
	}
	if err := os.Remove(path); err != nil {
		return "", fmt.Errorf("remove the menu entry: %w", err)
	}
	return path, nil
}

// pathIn returns the path of the entry below the data directory data.
func pathIn(data string) string {
	return filepath.Join(data, "applications", fileName)
}

// content returns the entry that starts the game in the directory game.
func content(game string) string {
	program := argumentEscapes.Replace(filepath.Join(game, "bin", "snake"))
	return strings.Join([]string{
		"[Desktop Entry]",
		"Type=Application",
		"Name=Snake",
		"Comment=Steer the snake to its food",
		"Exec=" + valueEscapes.Replace(`env SNAKE_START=1 "`+program+`" --error-window`),
		"Icon=" + valueEscapes.Replace(filepath.Join(game, "icon.svg")),
		"Terminal=false",
		"Categories=Game;ArcadeGame;",
		"StartupNotify=false",
		"StartupWMClass=snake",
		checkoutKey + "=" + valueEscapes.Replace(game),
		"",
	}, "\n")
}

// readCheckout returns the directory of the game that the entry at path starts.
func readCheckout(path string) (string, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", ErrForeign
	}
	text, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	for line := range strings.Lines(string(text)) {
		if value, isMarked := strings.CutPrefix(strings.TrimSuffix(line, "\n"), checkoutKey+"="); isMarked {
			return valueUnescapes.Replace(value), nil
		}
	}
	return "", ErrForeign
}

// replaceFile puts a file with text at path in one move, and leaves no other file behind.
func replaceFile(path, text string) error {
	temporary, err := os.CreateTemp(filepath.Dir(path), "."+fileName+".tmp-*")
	if err != nil {
		return err
	}
	_, err = temporary.WriteString(text)
	err = errors.Join(err, temporary.Chmod(0o644), temporary.Close())
	if err == nil {
		err = os.Rename(temporary.Name(), path)
	}
	if err != nil {
		return errors.Join(err, os.Remove(temporary.Name()))
	}
	return nil
}
