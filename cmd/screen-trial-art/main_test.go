package main

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/png"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/cloveclovedev/airship/internal/screentrial"
)

// The committed files, seen from the directory of this package.
const (
	scenePath   = "../../screen-trial/art/scene.json"
	texturesDir = "../../screen-trial/art/textures"
)

// sceneTextures returns the sorted texture names of the committed scene.
func sceneTextures(t *testing.T) []string {
	t.Helper()
	f, err := os.Open(scenePath)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	s, err := screentrial.Load(f)
	if err != nil {
		t.Fatal(err)
	}
	return textureNames(s)
}

// readTexture decodes the committed PNG file of the texture name.
func readTexture(t *testing.T, name string) image.Image {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(texturesDir, name+".png"))
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("decode %s: %v", name, err)
	}
	return img
}

func TestTexturesMatchTheScene(t *testing.T) {
	var want []string
	for _, name := range sceneTextures(t) {
		want = append(want, name+".png")
	}
	entries, err := os.ReadDir(texturesDir)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, e := range entries {
		// git tracks no hidden file here, such as the .DS_Store of Finder.
		if strings.HasPrefix(e.Name(), ".") {
			continue
		}
		got = append(got, e.Name())
	}
	sort.Strings(got)
	if len(got) != len(want) {
		t.Fatalf("textures = %q, want %q", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("textures = %q, want %q", got, want)
		}
	}
}

func TestRunWritesTheCommittedFiles(t *testing.T) {
	out := t.TempDir()
	if code := run([]string{"-scene", scenePath, "-out", out}); code != 0 {
		t.Fatalf("run = %d, want 0", code)
	}
	names := sceneTextures(t)
	entries, err := os.ReadDir(out)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != len(names) {
		t.Errorf("run wrote %d files, want %d", len(entries), len(names))
	}
	for _, name := range names {
		got, err := os.ReadFile(filepath.Join(out, name+".png"))
		if err != nil {
			t.Fatal(err)
		}
		want, err := os.ReadFile(filepath.Join(texturesDir, name+".png"))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got, want) {
			t.Errorf("%s.png differs from the committed file: run go run ./cmd/screen-trial-art", name)
		}
	}
}

func TestRunRemovesStaleTextures(t *testing.T) {
	out := t.TempDir()
	stale := filepath.Join(out, "floor_old.png")
	other := filepath.Join(out, "notes.txt")
	for _, p := range []string{stale, other} {
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if code := run([]string{"-scene", scenePath, "-out", out}); code != 0 {
		t.Fatalf("run = %d, want 0", code)
	}
	if _, err := os.Stat(stale); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("stat %s: %v, want that the file is removed", stale, err)
	}
	if _, err := os.Stat(other); err != nil {
		t.Errorf("stat %s: %v, want that the file stays", other, err)
	}
}

func TestTexturesHaveDetail(t *testing.T) {
	for _, name := range sceneTextures(t) {
		img := readTexture(t, name)
		colors := map[color.NRGBA]bool{}
		b := img.Bounds()
		for y := b.Min.Y; y < b.Max.Y; y++ {
			for x := b.Min.X; x < b.Max.X; x++ {
				colors[color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)] = true
			}
		}
		if len(colors) < 4 {
			t.Errorf("%s has %d colors, want at least 4", name, len(colors))
		}
	}
}

func TestDogHasTransparentPixels(t *testing.T) {
	img := readTexture(t, "dog_apricot")
	b := img.Bounds()
	clear, opaque := 0, 0
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			_, _, _, a := img.At(x, y).RGBA()
			switch a {
			case 0:
				clear++
			case 0xffff:
				opaque++
			}
		}
	}
	if clear == 0 || opaque == 0 {
		t.Errorf("dog_apricot has %d transparent and %d opaque pixels, want both", clear, opaque)
	}
}

func TestTexturesAreSmall(t *testing.T) {
	total := int64(0)
	for _, name := range sceneTextures(t) {
		info, err := os.Stat(filepath.Join(texturesDir, name+".png"))
		if err != nil {
			t.Fatal(err)
		}
		total += info.Size()
	}
	if total >= 1<<20 {
		t.Errorf("the textures hold %d bytes, want less than 1 MB", total)
	}
}

func TestRunFails(t *testing.T) {
	cases := []struct {
		name string
		args []string
		want int
	}{
		{"help", []string{"-h"}, 0},
		{"unknown flag", []string{"-nope"}, 2},
		{"extra argument", []string{"-scene", scenePath, "-out", t.TempDir(), "extra"}, 1},
		{"missing scene", []string{"-scene", filepath.Join(t.TempDir(), "none.json"), "-out", t.TempDir()}, 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := run(c.args); got != c.want {
				t.Errorf("run(%q) = %d, want %d", c.args, got, c.want)
			}
		})
	}
}

func TestDrawFailsOnAnUnknownName(t *testing.T) {
	if _, err := draw("no_such_texture"); err == nil {
		t.Error("draw returned no error for an unknown name")
	}
}
