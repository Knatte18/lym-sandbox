// picture_test.go tests that a picture is saved whole and that no existing file is lost.

package picture_test

import (
	"errors"
	"image"
	"image/color"
	"image/png"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/Knatte18/lym-test/snake/game/picture"
)

func TestSaveWritesNewPictureAndKeepsExistingFile(t *testing.T) {
	t.Parallel()
	green := color.RGBA{G: 0xff, A: 0xff}
	img := image.NewRGBA(image.Rect(0, 0, 3, 2))
	img.SetRGBA(2, 1, green)
	path := filepath.Join(t.TempDir(), "frame.png")

	if err := picture.CheckUnused(path); err != nil {
		t.Fatalf("CheckUnused before the save: %v", err)
	}
	if err := picture.Save(path, img); err != nil {
		t.Fatal(err)
	}
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { file.Close() })
	saved, err := png.Decode(file)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := saved.Bounds(), image.Rect(0, 0, 3, 2); got != want {
		t.Errorf("saved bounds = %v; want %v", got, want)
	}
	if got := color.RGBAModel.Convert(saved.At(2, 1)); got != green {
		t.Errorf("saved pixel = %v; want %v", got, green)
	}

	const kept = "the user's own file"
	if err := os.WriteFile(path, []byte(kept), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := picture.CheckUnused(path); !errors.Is(err, fs.ErrExist) {
		t.Errorf("CheckUnused on an existing file = %v; want fs.ErrExist", err)
	}
	if err := picture.Save(path, img); !errors.Is(err, fs.ErrExist) {
		t.Errorf("Save over an existing file = %v; want fs.ErrExist", err)
	}
	if got, err := os.ReadFile(path); err != nil || string(got) != kept {
		t.Errorf("existing file holds %q, %v; want %q", got, err, kept)
	}
}
