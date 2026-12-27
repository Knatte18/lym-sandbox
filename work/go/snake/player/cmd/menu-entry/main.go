// Package main installs or removes the menu entry of the game in the checkout this program was built in.
//
//	menu-entry install|uninstall
//
// The entry goes below XDG_DATA_HOME, or below ~/.local/share when that is unset.
package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/Knatte18/lym-test/snake/player/menuentry"
)

// main does what the command line names, and exits with 2 on wrong usage and with 1 on any other failure.
func main() {
	if len(os.Args) != 2 || os.Args[1] != "install" && os.Args[1] != "uninstall" {
		fmt.Fprintln(os.Stderr, "usage: menu-entry install|uninstall")
		os.Exit(2)
	}
	if err := run(os.Args[1] == "install"); err != nil {
		fmt.Fprintln(os.Stderr, "menu-entry:", err)
		os.Exit(1)
	}
}

// run installs the entry or removes it, and says what it did.
func run(isInstall bool) error {
	program, err := os.Executable()
	if err != nil {
		return fmt.Errorf("find the game: %w", err)
	}
	game := filepath.Dir(filepath.Dir(program))
	data, err := dataDirectory()
	if err != nil {
		return err
	}
	if isInstall {
		path, err := menuentry.Install(data, game)
		if err != nil {
			return err
		}
		fmt.Println("installed the menu entry", path)
		return nil
	}
	path, err := menuentry.Uninstall(data, game)
	if errors.Is(err, fs.ErrNotExist) {
		fmt.Println("no menu entry is installed in", data)
		return nil
	}
	if err != nil {
		return err
	}
	fmt.Println("removed the menu entry", path)
	return nil
}

// dataDirectory returns the directory that holds the user's own menu entries.
func dataDirectory() (string, error) {
	data := os.Getenv("XDG_DATA_HOME")
	if data == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("find the directory of the menu entries: %w", err)
		}
		return filepath.Join(home, ".local", "share"), nil
	}
	if !filepath.IsAbs(data) {
		// Desktops ignore a relative path, so an entry below it would never be found.
		return "", fmt.Errorf("XDG_DATA_HOME is %q; it must be an absolute path", data)
	}
	return data, nil
}
