// Mkicon generates Gosthy's app icon from one geometric source of truth:
//
//	resources/icon.png          dark 1024×1024 PNG fallback (824×824 squircle)
//	resources/AppIcon.icon/     Icon Composer document (Light, Dark, Tinted)
//
//	go run ./tools/mkicon
//	go run ./tools/mkicon -check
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
			fmt.Fprintf(os.Stderr, "usage: mkicon [-check]\n")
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
	return writePNG(root)
}

func checkResources(root string) error {
	tmp, err := os.MkdirTemp("", "gosthy-mkicon-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	if err := generate(tmp); err != nil {
		return err
	}
	want := filepath.Join(tmp, "resources")
	got := filepath.Join(root, "resources")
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
			return fmt.Errorf("%s: %w (run go run ./tools/mkicon)", path, err)
		}
		if !bytes.Equal(bWant, bGot) {
			return fmt.Errorf("%s is stale; run go run ./tools/mkicon", path)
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
			return "", fmt.Errorf("mkicon: not inside the Gosthy repository")
		}
	}
}
