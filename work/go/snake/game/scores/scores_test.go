// scores_test.go tests which high scores survive a reload and what happens to a score file that cannot be read.

package scores_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/Knatte18/lym-test/snake/game/rules"
	"github.com/Knatte18/lym-test/snake/game/scores"
)

// namesIn returns the names of the files in directory.
func namesIn(t *testing.T, directory string) []string {
	t.Helper()
	entries, err := os.ReadDir(directory)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	return names
}

func TestHighScoresSurviveAReloadPerBoardSizeAndSpeed(t *testing.T) {
	t.Parallel()
	played := rules.Settings{Width: 20, Height: 15, StartSpeed: 8, TopSpeed: 16, SpeedGrowth: 0.2}
	others := []rules.Settings{
		{Width: 15, Height: 20, StartSpeed: 8, TopSpeed: 16, SpeedGrowth: 0.2},
		{Width: 20, Height: 15, StartSpeed: 7.5, TopSpeed: 16, SpeedGrowth: 0.2},
		{Width: 20, Height: 15, StartSpeed: 8, TopSpeed: 17, SpeedGrowth: 0.2},
		{Width: 20, Height: 15, StartSpeed: 8, TopSpeed: 16, SpeedGrowth: 0.3},
	}
	directory := t.TempDir()
	path := filepath.Join(directory, "scores.json")
	link := filepath.Join(t.TempDir(), "link.json")
	if err := os.Symlink(path, link); err != nil {
		t.Fatal(err)
	}

	first, _, err := scores.Open("", path)
	if err != nil {
		t.Fatal(err)
	}
	if err := first.SaveNew(); err != nil || len(namesIn(t, directory)) > 0 {
		t.Errorf("SaveNew with nothing new = %v, and left %v", err, namesIn(t, directory))
	}
	first.Record(played, 7)
	first.Record(played, 5)
	first.Record(others[0], 3)
	if err := first.SaveNew(); err != nil {
		t.Fatal(err)
	}

	second, notice, err := scores.Open(link, "")
	if err != nil || notice != "" {
		t.Fatalf("notice %q, %v", notice, err)
	}
	if got := second.Best(played); got != 7 {
		t.Errorf("high score after a reload = %d; want 7", got)
	}
	for i, want := range []int{3, 0, 0, 0} {
		if got := second.Best(others[i]); got != want {
			t.Errorf("high score of %+v = %d; want %d", others[i], got, want)
		}
	}

	second.Record(played, 9)
	if err := second.Save(); err != nil {
		t.Fatal(err)
	}
	third, _, err := scores.Open(path, "")
	if err != nil || third.Best(played) != 9 || third.Best(others[0]) != 3 {
		t.Errorf("after a save through a link: %+v, %v; want 9 and 3", third, err)
	}
	if got := namesIn(t, directory); !slices.Equal(got, []string{"scores.json"}) {
		t.Errorf("files after the saves = %v", got)
	}
}

func TestUnreadableScoreFileIsNeverLost(t *testing.T) {
	t.Parallel()
	settings := rules.Settings{Width: 20, Height: 20, StartSpeed: 8, TopSpeed: 16, SpeedGrowth: 0.2}
	for name, content := range map[string]string{
		"Not JSON":                  "width = 20\n",
		"Another program's list":    `[{"name": "Kari", "score": 4}]`,
		"List without what it says": `[{}]`,
		"More after the list":       "[] []",
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			directory := t.TempDir()
			path := filepath.Join(directory, "scores.json")
			earlier := path + ".unreadable-1"
			for file, text := range map[string]string{path: content, earlier: "earlier"} {
				if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
					t.Fatal(err)
				}
			}

			if _, _, err := scores.Open(path, filepath.Join(directory, "other.json")); err == nil {
				t.Error("a named file that is unreadable gave no error")
			}
			if got, _ := os.ReadFile(path); string(got) != content {
				t.Errorf("the named file now holds %q; want %q", got, content)
			}

			file, notice, err := scores.Open("", path)
			if err != nil || notice == "" || file.Best(settings) != 0 {
				t.Fatalf("the default file: notice %q, %v", notice, err)
			}
			file.Record(settings, 1)
			if err := file.Save(); err != nil {
				t.Fatal(err)
			}
			for file, want := range map[string]string{path + ".unreadable-2": content, earlier: "earlier"} {
				if got, err := os.ReadFile(file); err != nil || string(got) != want {
					t.Errorf("%s holds %q, %v; want %q", file, got, err, want)
				}
			}
		})
	}
}

func TestOpenApartRefusesTheDefaultFile(t *testing.T) {
	t.Parallel()
	directory, elsewhere := t.TempDir(), t.TempDir()
	standard := filepath.Join(directory, "scores.json")
	directoryLink, fileLink := filepath.Join(elsewhere, "directory"), filepath.Join(elsewhere, "file")
	for link, target := range map[string]string{directoryLink: directory, fileLink: standard} {
		if err := os.Symlink(target, link); err != nil {
			t.Fatal(err)
		}
	}
	for _, exists := range []bool{false, true} {
		if exists {
			if err := os.WriteFile(standard, nil, 0o644); err != nil {
				t.Fatal(err)
			}
		}
		for _, given := range []string{"", standard, filepath.Join(directoryLink, "scores.json"), fileLink} {
			if _, err := scores.OpenApart(given, standard); err == nil {
				t.Errorf("OpenApart(%q) gave no error; the default file exists: %v", given, exists)
			}
		}
		if _, err := scores.OpenApart(filepath.Join(elsewhere, "scores.json"), standard); err != nil {
			t.Errorf("OpenApart of another file = %v", err)
		}
	}
}
