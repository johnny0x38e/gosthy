// Icon generates Gosthy's app icon from one geometric source of truth:
//
//	resources/icon.png          dark 1024×1024 PNG fallback (824×824 squircle)
//	resources/AppIcon.icon/     Icon Composer document (Light, Dark, Tinted)
//	assets/app-icon/{dark,light}.png  small copies for the About page
//
// resources/icon-light.png is the Light appearance exported from AppIcon.icon
// for Windows and Linux, which show one icon in every appearance. This
// generator and -check leave it alone.
//
// The app embeds assets rather than resources, so the About page shows scaled
// copies of both PNG fallbacks.
//
//	go run ./tools/icon
//	go run ./tools/icon -check
package main

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

func main() {
	check := false
	for _, a := range os.Args[1:] {
		switch a {
		case "-check":
			check = true
		default:
			fmt.Fprintf(os.Stderr, "usage: icon [-check]\n")
			os.Exit(2)
		}
	}
	root, err := findRoot()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if check {
		if err := checkResources(root); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	if err := generate(root); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func generate(root string) error {
	if err := writeIconDocument(root); err != nil {
		return err
	}
	if err := writePNG(root); err != nil {
		return err
	}
	return writeAppIconPNGs(root)
}

func checkResources(root string) error {
	tmp, err := os.MkdirTemp("", "gosthy-icon-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	// icon-light.png is an input: copy it so generate finds it in tmp.
	light, err := os.ReadFile(filepath.Join(root, "resources", "icon-light.png"))
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(tmp, "resources"), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(tmp, "resources", "icon-light.png"), light, 0o644); err != nil {
		return err
	}
	if err := generate(tmp); err != nil {
		return err
	}
	for _, dir := range []string{"resources", filepath.Join("assets", "app-icon")} {
		if err := compareTree(filepath.Join(tmp, dir), filepath.Join(root, dir)); err != nil {
			return err
		}
	}
	return nil
}

// compareTree reports the generated files in want that got lacks or differs
// from. Files only got has stay, as icon-light.png does in resources.
func compareTree(want, got string) error {
	return fs.WalkDir(os.DirFS(want), ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		bWant, err := os.ReadFile(filepath.Join(want, path))
		if err != nil {
			return err
		}
		bGot, err := os.ReadFile(filepath.Join(got, path))
		if err != nil {
			return fmt.Errorf("%s: %w (run go run ./tools/icon)", path, err)
		}
		if !bytes.Equal(bWant, bGot) {
			return fmt.Errorf("%s is stale; run go run ./tools/icon", path)
		}
		return nil
	})
}

func findRoot() (string, error) {
	wd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for d := wd; ; d = filepath.Dir(d) {
		if _, err := os.Stat(filepath.Join(d, "mygo.json")); err == nil {
			return d, nil
		}
		if d == filepath.Dir(d) {
			return "", fmt.Errorf("icon: not inside the Gosthy repository")
		}
	}
}
