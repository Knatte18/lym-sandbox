// config_test.go tests which file each value comes from and what the errors name.

package config_test

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Knatte18/lym-test/snake/game/config"
	"github.com/Knatte18/lym-test/snake/game/rules"
)

var standard = rules.Settings{Width: 20, Height: 20, StartSpeed: 8, TopSpeed: 16, SpeedGrowth: 0.2}

// writeFiles returns a new directory that holds files, given as name and content.
func writeFiles(t *testing.T, files map[string]string) string {
	t.Helper()
	directory := t.TempDir()
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(directory, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return directory
}

func TestValuesComeFromTheFilesAndThenTheDefaults(t *testing.T) {
	t.Parallel()
	committed, err := os.ReadFile("../../config.toml")
	if err != nil {
		t.Fatal(err)
	}
	const other = "width = 30\nheight = 15\nstart_speed = 4\ntop_speed = 6.5\nspeed_growth = 0\n"
	tests := []struct {
		name  string
		files map[string]string
		// alone names the file to load by itself, and is empty when the directory is loaded.
		alone string
		want  rules.Settings
	}{
		{name: "Committed file", files: map[string]string{"config.toml": string(committed)}, want: standard},
		{name: "No file", want: standard},
		{name: "Every key", files: map[string]string{"config.toml": other},
			want: rules.Settings{Width: 30, Height: 15, StartSpeed: 4, TopSpeed: 6.5}},
		{name: "Own file replaces some values", files: map[string]string{
			"config.toml": other, "config.local.toml": "width = 100\nstart_speed = 5\n"},
			want: rules.Settings{Width: 100, Height: 15, StartSpeed: 5, TopSpeed: 6.5}},
		{name: "Own file without the shared one", files: map[string]string{"config.local.toml": "height = 5"},
			want: rules.Settings{Width: 20, Height: 5, StartSpeed: 8, TopSpeed: 16, SpeedGrowth: 0.2}},
		{name: "Speeds that fit only once merged", files: map[string]string{
			"config.toml": "start_speed = 20", "config.local.toml": "top_speed = 30"},
			want: rules.Settings{Width: 20, Height: 20, StartSpeed: 20, TopSpeed: 30, SpeedGrowth: 0.2}},
		{name: "One file alone", files: map[string]string{
			"config.toml": other, "config.local.toml": other, "mine.toml": "width = 7"}, alone: "mine.toml",
			want: rules.Settings{Width: 7, Height: 20, StartSpeed: 8, TopSpeed: 16, SpeedGrowth: 0.2}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			directory := writeFiles(t, tt.files)
			got, err := config.LoadDirectory(directory)
			if tt.alone != "" {
				got, err = config.LoadFile(filepath.Join(directory, tt.alone))
			}
			if err != nil || got != tt.want {
				t.Errorf("settings %+v, %v; want %+v", got, err, tt.want)
			}
		})
	}
}

func TestErrorsNameFileKeyValueAndWhatIsAllowed(t *testing.T) {
	t.Parallel()
	const size, speed = "a whole number from 5 to 100", "a number from 1 to 30"
	tests := []struct {
		name        string
		shared, own string
		want        []string
	}{
		{"Width of zero", "width = 0", "", []string{"/config.toml", "width = 0 ", size}},
		{"Number too large for its type", "width = 99999999999999999999", "",
			[]string{"/config.toml", `"width"`, "99999999999999999999", size}},
		{"Value the own file replaces", "height = 101", "height = 9", []string{"/config.toml", "height = 101 ", size}},
		{"Fraction of a cell", "", "width = 20.0", []string{"/config.local.toml", "width = 20.0 ", size}},
		{"Text", "", `start_speed = "8"`, []string{"/config.local.toml", `start_speed = "8" `, speed}},
		{"Not a number", "top_speed = nan", "", []string{"/config.toml", "top_speed = NaN ", speed}},
		{"Endless growth", "speed_growth = inf", "", []string{"/config.toml", "speed_growth = +Inf ", "a finite number of 0 or more"}},
		{"Negative growth", "speed_growth = -0.1", "", []string{"/config.toml", "speed_growth = -0.1 ", "a finite number of 0 or more"}},
		{"Unknown key", "", "widht = 30", []string{"/config.local.toml", `"widht"`, "30", "width, height, start_speed, top_speed, speed_growth"}},
		{"Two faults", "width = 4\nheight = 4", "", []string{"width = 4 ", "height = 4 "}},
		{"Not TOML", "width 20", "", []string{"/config.toml", "line 1"}},
		{"Start speed above the default top speed", "", "start_speed = 20",
			[]string{"start_speed = 20 from ", "/config.local.toml", "top_speed = 16 from the defaults"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			directory := writeFiles(t, map[string]string{"config.toml": tt.shared, "config.local.toml": tt.own})
			got, err := config.LoadDirectory(directory)
			if err == nil {
				t.Fatalf("settings %+v and no error", got)
			}
			for _, part := range tt.want {
				if !strings.Contains(err.Error(), part) {
					t.Errorf("error %q does not name %q", err, part)
				}
			}
		})
	}

	missing := filepath.Join(t.TempDir(), "missing.toml")
	if _, err := config.LoadFile(missing); !errors.Is(err, fs.ErrNotExist) || !strings.Contains(err.Error(), missing) {
		t.Errorf("LoadFile of a missing file = %v; want fs.ErrNotExist naming %s", err, missing)
	}
}
