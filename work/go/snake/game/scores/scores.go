// Package scores keeps high scores in a JSON file, one for each combination of board size and speeds.
package scores

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"github.com/Knatte18/lym-test/snake/game/rules"
)

// maxLinks is how many symbolic links in a row a path may lead through.
const maxLinks = 40

// File is a score file and the high scores of this run, which reach the file on a save.
type File struct {
	path string
	best map[rules.Settings]int
	// unsaved is set while best holds a high score that no save has written.
	unsaved bool
}

// entry is one high score as the file holds it.
type entry struct {
	Width       int     `json:"width"`
	Height      int     `json:"height"`
	StartSpeed  float64 `json:"start_speed"`
	TopSpeed    float64 `json:"top_speed"`
	SpeedGrowth float64 `json:"speed_growth"`
	Score       int     `json:"score"`
}

// Open returns the score file at given, or the one at standard when given is empty.
// A file that is empty or does not exist holds no scores.
// An unreadable file at standard is renamed, and notice then tells the player so; one at given is left as it is.
func Open(given, standard string) (file *File, notice string, err error) {
	if given != "" {
		file, err := load(given)
		return file, "", err
	}
	file, err = load(standard)
	if err == nil {
		return file, "", nil
	}
	path, resolveErr := resolve(standard)
	if resolveErr != nil {
		return nil, "", resolveErr
	}
	aside, renameErr := setAside(path)
	if renameErr != nil {
		return nil, "", errors.Join(err, renameErr)
	}
	notice = fmt.Sprintf("%s was unreadable and is now %s", filepath.Base(path), filepath.Base(aside))
	return &File{path: path, best: map[rules.Settings]int{}}, notice, nil
}

// OpenApart returns the score file at given, which must be named and must not be the one at standard.
// Links are resolved before the two are compared.
func OpenApart(given, standard string) (*File, error) {
	if given == "" {
		return nil, fmt.Errorf("no score file is named; name one other than %s", standard)
	}
	path, err := resolve(given)
	if err != nil {
		return nil, err
	}
	resolvedStandard, err := resolve(standard)
	if err != nil {
		return nil, err
	}
	if path == resolvedStandard {
		return nil, fmt.Errorf("the score file %s is the default one; name another", given)
	}
	return load(path)
}

// Best returns the high score of settings, and 0 when there is none.
func (f *File) Best(settings rules.Settings) int {
	return f.best[settings]
}

// Record makes score the high score of settings when it is higher than the present one.
func (f *File) Record(settings rules.Settings, score int) {
	if score > f.best[settings] {
		f.best[settings] = score
		f.unsaved = true
	}
}

// SaveNew saves when there is a high score that no save has written.
func (f *File) SaveNew() error {
	if !f.unsaved {
		return nil
	}
	return f.Save()
}

// Save replaces the file with one that holds the present high scores, and leaves it as it was on an error.
func (f *File) Save() error {
	entries := []entry{}
	for s, score := range f.best {
		entries = append(entries, entry{
			Width: s.Width, Height: s.Height,
			StartSpeed: s.StartSpeed, TopSpeed: s.TopSpeed, SpeedGrowth: s.SpeedGrowth,
			Score: score,
		})
	}
	slices.SortFunc(entries, func(a, b entry) int {
		return cmp.Or(cmp.Compare(a.Width, b.Width), cmp.Compare(a.Height, b.Height),
			cmp.Compare(a.StartSpeed, b.StartSpeed), cmp.Compare(a.TopSpeed, b.TopSpeed),
			cmp.Compare(a.SpeedGrowth, b.SpeedGrowth))
	})
	content, err := json.MarshalIndent(entries, "", "  ")
	if err != nil {
		return fmt.Errorf("save the high scores: %w", err)
	}
	if err := replaceFile(f.path, append(content, '\n')); err != nil {
		return fmt.Errorf("save the high scores: %w", err)
	}
	f.unsaved = false
	return nil
}

// replaceFile puts a file with content at path in one move, and leaves no other file behind.
func replaceFile(path string, content []byte) error {
	temporary, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".tmp-*")
	if err != nil {
		return err
	}
	_, err = temporary.Write(content)
	err = errors.Join(err, temporary.Close())
	if err == nil {
		err = os.Rename(temporary.Name(), path)
	}
	if err != nil {
		return errors.Join(err, os.Remove(temporary.Name()))
	}
	return nil
}

// load returns the score file that path leads to.
func load(path string) (*File, error) {
	path, err := resolve(path)
	if err != nil {
		return nil, err
	}
	content, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("read the high scores: %w", err)
	}
	best, err := parse(content)
	if err != nil {
		return nil, fmt.Errorf("read the high scores in %s: %w", path, err)
	}
	return &File{path: path, best: best}, nil
}

// parse returns the high scores in the content of a score file.
// It takes nothing but such content, since a save replaces the whole file.
func parse(content []byte) (map[rules.Settings]int, error) {
	best := map[rules.Settings]int{}
	if len(bytes.TrimSpace(content)) == 0 {
		return best, nil
	}
	decoder := json.NewDecoder(bytes.NewReader(content))
	decoder.DisallowUnknownFields()
	var entries []entry
	if err := decoder.Decode(&entries); err != nil {
		return nil, err
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return nil, errors.New("there is more after the list of scores")
	}
	for i, e := range entries {
		if e.Width <= 0 || e.Height <= 0 || e.Score <= 0 {
			return nil, fmt.Errorf("score %d in the list lacks a width, a height or a score above 0", i+1)
		}
		settings := rules.Settings{
			Width: e.Width, Height: e.Height,
			StartSpeed: e.StartSpeed, TopSpeed: e.TopSpeed, SpeedGrowth: e.SpeedGrowth,
		}
		best[settings] = max(best[settings], e.Score)
	}
	return best, nil
}

// resolve returns the absolute path that path leads to through symbolic links.
// The file need not exist, but its directory must.
func resolve(path string) (string, error) {
	resolved, err := filepath.Abs(path)
	if err != nil {
		return "", fmt.Errorf("find the score file: %w", err)
	}
	for range maxLinks {
		directory, err := filepath.EvalSymlinks(filepath.Dir(resolved))
		if err != nil {
			return "", fmt.Errorf("find the directory of the score file %s: %w", path, err)
		}
		resolved = filepath.Join(directory, filepath.Base(resolved))
		target, err := os.Readlink(resolved)
		if err != nil {
			// Not a link, or no file at all.
			return resolved, nil
		}
		if !filepath.IsAbs(target) {
			target = filepath.Join(directory, target)
		}
		resolved = target
	}
	return "", fmt.Errorf("the score file %s leads through too many links", path)
}

// setAside renames the file at path to a name beside it that no file has, and returns that name's path.
func setAside(path string) (string, error) {
	for number := 1; ; number++ {
		aside := fmt.Sprintf("%s.unreadable-%d", path, number)
		_, err := os.Lstat(aside)
		if err == nil {
			continue
		}
		if !errors.Is(err, fs.ErrNotExist) {
			return "", err
		}
		return aside, os.Rename(path, aside)
	}
}
