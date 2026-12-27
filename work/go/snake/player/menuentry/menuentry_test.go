// menuentry_test.go tests which files an install and an uninstall may touch, and what the entry starts.

package menuentry_test

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Knatte18/lym-test/snake/player/menuentry"
)

func TestInstallAndUninstallTouchOnlyTheProjectsOwnEntry(t *testing.T) {
	t.Parallel()
	data := filepath.Join(t.TempDir(), "data")
	entry := filepath.Join(data, "applications", "snake.desktop")
	const mine, other = `/home/me/100% \my "$games"/snake`, "/home/me/other/snake"

	if _, err := menuentry.Uninstall(data, mine); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("Uninstall without an entry = %v; want fs.ErrNotExist", err)
	}
	for _, game := range []string{other, mine} {
		if path, err := menuentry.Install(data, game); err != nil || path != entry {
			t.Fatalf("Install for %s = %q, %v; want %q", game, path, err, entry)
		}
	}
	content, err := os.ReadFile(entry)
	if err != nil {
		t.Fatal(err)
	}
	// The quoted argument escapes the path once, and the value of the key escapes that again.
	wantExec := `Exec=env SNAKE_START=1 "/home/me/100%% \\\\my \\"\\$games\\"/snake/bin/snake" --error-window` + "\n"
	if !strings.Contains(string(content), wantExec) {
		t.Errorf("the entry is\n%s\nwant the line %s", content, wantExec)
	}
	if left, err := os.ReadDir(filepath.Dir(entry)); err != nil || len(left) != 1 {
		t.Errorf("files beside the entry: %v, %v", left, err)
	}
	if _, err := menuentry.Uninstall(data, other); !errors.Is(err, menuentry.ErrOtherCheckout) || !strings.Contains(err.Error(), mine) {
		t.Errorf("Uninstall from another checkout = %v; want ErrOtherCheckout that names %s", err, mine)
	}
	if after, err := os.ReadFile(entry); err != nil || string(after) != string(content) {
		t.Errorf("the entry after the refusal is %q, %v", after, err)
	}
	if _, err := menuentry.Uninstall(data, mine); err != nil {
		t.Errorf("Uninstall = %v", err)
	}
	if _, err := os.Lstat(entry); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("the entry after Uninstall: %v", err)
	}

	const foreign = "[Desktop Entry]\nType=Application\nName=Another snake\nExec=snake\n"
	if err := os.WriteFile(entry, []byte(foreign), 0o644); err != nil {
		t.Fatal(err)
	}
	for name, change := range map[string]func(string, string) (string, error){
		"Install": menuentry.Install, "Uninstall": menuentry.Uninstall,
	} {
		if _, err := change(data, mine); !errors.Is(err, menuentry.ErrForeign) {
			t.Errorf("%s over a foreign entry = %v; want ErrForeign", name, err)
		}
		if after, err := os.ReadFile(entry); err != nil || string(after) != foreign {
			t.Errorf("the foreign entry after %s is %q, %v", name, after, err)
		}
	}
}
