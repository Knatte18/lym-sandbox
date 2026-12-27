// Package config reads the board size and the speeds of the game from TOML files.
//
// Every error names the file, the key, the value and what is allowed, as far as the error has them.
package config

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/BurntSushi/toml"

	"github.com/Knatte18/lym-test/snake/game/rules"
)

const (
	sharedFile = "config.toml"
	ownFile    = "config.local.toml"
)

// The keys of a config file.
const (
	keyWidth       = "width"
	keyHeight      = "height"
	keyStartSpeed  = "start_speed"
	keyTopSpeed    = "top_speed"
	keySpeedGrowth = "speed_growth"
)

// key is one key of a config file, with its range and the value it has when no file sets it.
type key struct {
	name     string
	standard float64
	min, max float64
	whole    bool
	// allowed says in words which values the range holds.
	allowed string
}

var keys = []key{
	{name: keyWidth, standard: 20, min: 5, max: 100, whole: true, allowed: "a whole number from 5 to 100"},
	{name: keyHeight, standard: 20, min: 5, max: 100, whole: true, allowed: "a whole number from 5 to 100"},
	{name: keyStartSpeed, standard: 8, min: 1, max: 30, allowed: "a number from 1 to 30"},
	{name: keyTopSpeed, standard: 16, min: 1, max: 30, allowed: "a number from 1 to 30"},
	{name: keySpeedGrowth, standard: 0.2, min: 0, max: math.MaxFloat64, allowed: "a finite number of 0 or more"},
}

// setting is the value of one key and where it came from, a file's path or "the defaults".
type setting struct {
	value  float64
	source string
}

// LoadDirectory returns the settings of the directory's config.toml, with the values config.local.toml sets in their place.
// Either file may be missing, and a key that neither sets has its default.
func LoadDirectory(directory string) (rules.Settings, error) {
	settings := defaults()
	for _, name := range []string{sharedFile, ownFile} {
		values, err := readFile(filepath.Join(directory, name))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return rules.Settings{}, err
		}
		maps.Copy(settings, values)
	}
	return merge(settings)
}

// LoadFile returns the settings of the file at path alone, which must exist.
// A key that it does not set has its default.
func LoadFile(path string) (rules.Settings, error) {
	values, err := readFile(path)
	if err != nil {
		return rules.Settings{}, err
	}
	settings := defaults()
	maps.Copy(settings, values)
	return merge(settings)
}

// defaults returns every key with the value it has when no file sets it.
func defaults() map[string]setting {
	settings := map[string]setting{}
	for _, k := range keys {
		settings[k.name] = setting{value: k.standard, source: "the defaults"}
	}
	return settings
}

// readFile returns the values that the file at path sets, each within its range.
func readFile(path string) (map[string]setting, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read the config: %w", err)
	}
	var values map[string]any
	if _, err := toml.Decode(string(content), &values); err != nil {
		var parseError toml.ParseError
		// LastKey names the key of a number too large for its type, but may name an earlier one on a syntax error.
		if errors.As(err, &parseError) && strings.Contains(parseError.Message, "is out of range") {
			i := slices.IndexFunc(keys, func(k key) bool { return k.name == parseError.LastKey })
			if i >= 0 {
				allowed := keys[i].allowed
				// speed_growth has no upper bound that would tell the reader what to change.
				if keys[i].name == keySpeedGrowth && strings.HasSuffix(parseError.Message, "for int64") {
					allowed += ", and write one this large as a float, such as 1e20"
				}
				return nil, fmt.Errorf("read the config %s: %w; use %s", path, err, allowed)
			}
		}
		return nil, fmt.Errorf("read the config %s: %w", path, err)
	}

	settings := map[string]setting{}
	var errs []error
	for _, k := range keys {
		value, isSet := values[k.name]
		if !isSet {
			continue
		}
		delete(values, k.name)
		number, ok := k.parse(value)
		if !ok {
			errs = append(errs, fmt.Errorf("%s: %s = %s is not allowed; use %s", path, k.name, formatValue(value), k.allowed))
			continue
		}
		settings[k.name] = setting{value: number, source: path}
	}
	for _, name := range slices.Sorted(maps.Keys(values)) {
		errs = append(errs, fmt.Errorf("%s: unknown key %q with the value %s; the keys are %s",
			path, name, formatValue(values[name]), keyNames()))
	}
	return settings, errors.Join(errs...)
}

// parse returns value as a number, and reports whether it is one the key allows.
func (k key) parse(value any) (float64, bool) {
	var number float64
	switch v := value.(type) {
	case int64:
		number = float64(v)
	case float64:
		if k.whole {
			return 0, false
		}
		number = v
	default:
		return 0, false
	}
	// NaN fails both comparisons.
	return number, number >= k.min && number <= k.max
}

// merge returns the settings as the game uses them, when the speeds fit each other.
func merge(settings map[string]setting) (rules.Settings, error) {
	start, top := settings[keyStartSpeed], settings[keyTopSpeed]
	if start.value > top.value {
		return rules.Settings{}, fmt.Errorf("%s = %v from %s is above %s = %v from %s; the top speed must be no lower than the start speed",
			keyStartSpeed, start.value, start.source, keyTopSpeed, top.value, top.source)
	}
	return rules.Settings{
		Width:       int(settings[keyWidth].value),
		Height:      int(settings[keyHeight].value),
		StartSpeed:  start.value,
		TopSpeed:    top.value,
		SpeedGrowth: settings[keySpeedGrowth].value,
	}, nil
}

// keyNames returns the names of all keys as one text.
func keyNames() string {
	var names []string
	for _, k := range keys {
		names = append(names, k.name)
	}
	return strings.Join(names, ", ")
}

// formatValue returns value much as a TOML file writes it, so that text and fractions are told from whole numbers.
func formatValue(value any) string {
	switch v := value.(type) {
	case string:
		return strconv.Quote(v)
	case float64:
		text := strconv.FormatFloat(v, 'g', -1, 64)
		if v == math.Trunc(v) && !strings.ContainsAny(text, "eI") {
			text += ".0"
		}
		return text
	default:
		return fmt.Sprint(v)
	}
}
