// Command screen-trial-art draws the placeholder textures of the room
// trial. It reads the texture names of the scene and writes one PNG file for
// each name. The command draws every pixel itself, so the art is original,
// and it writes the same bytes on every run.
package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"image/png"
	"log"
	"os"
	"path/filepath"
	"sort"

	"github.com/cloveclovedev/airship/internal/screentrial"
)

// errBadFlags reports flags that the flag package has already printed, with the usage.
var errBadFlags = errors.New("bad flags")

func main() {
	os.Exit(run(os.Args[1:]))
}

// run writes the textures that the flags in args name, and returns the exit
// status.
func run(args []string) int {
	err := write(args)
	switch {
	case errors.Is(err, flag.ErrHelp):
		return 0
	case errors.Is(err, errBadFlags):
		return 2
	case err != nil:
		log.Print(err)
		return 1
	}
	return 0
}

// write reads the scene that the flags in args name, and writes the PNG file
// of each texture name of the scene into the output directory. It removes
// the other PNG files of the output directory.
func write(args []string) error {
	fs := flag.NewFlagSet("screen-trial-art", flag.ContinueOnError)
	scenePath := fs.String("scene", "screen-trial/art/scene.json", "path of the scene file")
	outDir := fs.String("out", "screen-trial/art/textures", "directory of the texture files")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return err
		}
		return errBadFlags
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("unexpected arguments %q: name the files with -scene and -out", fs.Args())
	}

	f, err := os.Open(*scenePath)
	if err != nil {
		return err
	}
	defer f.Close()
	scene, err := screentrial.Load(f)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		return err
	}
	names := textureNames(scene)
	if err := removeStale(*outDir, names); err != nil {
		return err
	}
	for _, name := range names {
		data, err := encode(name)
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(*outDir, name+".png"), data, 0o644); err != nil {
			return err
		}
	}
	return nil
}

// removeStale removes each PNG file in dir that names no texture of names,
// so that a removed or renamed texture leaves no file behind.
func removeStale(dir string, names []string) error {
	keep := map[string]bool{}
	for _, name := range names {
		keep[name+".png"] = true
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if e.Type().IsRegular() && filepath.Ext(e.Name()) == ".png" && !keep[e.Name()] {
			if err := os.Remove(filepath.Join(dir, e.Name())); err != nil {
				return err
			}
		}
	}
	return nil
}

// encode draws the texture name and returns its PNG bytes.
func encode(name string) ([]byte, error) {
	img, err := draw(name)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.BestCompression}
	if err := enc.Encode(&buf, img); err != nil {
		return nil, fmt.Errorf("encode the texture %q: %w", name, err)
	}
	return buf.Bytes(), nil
}

// textureNames returns each texture name of the scene once, in sorted order.
func textureNames(s screentrial.Scene) []string {
	seen := map[string]bool{}
	add := func(name string) { seen[name] = true }
	for _, r := range s.BaseFloors {
		add(r.Texture)
	}
	for _, r := range s.Rooms {
		add(r.Texture)
	}
	for _, w := range s.Walls {
		add(w.Texture)
	}
	for _, o := range s.Doors {
		add(o.Texture)
	}
	for _, o := range s.Windows {
		add(o.Texture)
	}
	for _, it := range s.Furniture {
		add(it.Texture)
	}
	add(s.Dog.Texture)
	for _, r := range s.Railings {
		add(r.Texture)
	}
	for _, l := range s.Lights {
		add(l.Texture)
	}
	for _, l := range s.FixedLights {
		add(l.Texture)
	}
	names := make([]string, 0, len(seen))
	for name := range seen {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}
