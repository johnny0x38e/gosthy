package main

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestGenerateMatchesResources(t *testing.T) {
	root, err := findRoot()
	if err != nil {
		t.Fatal(err)
	}
	if err := checkResources(root); err != nil {
		t.Fatal(err)
	}
}

func TestDarkPNGGrid(t *testing.T) {
	root, err := findRoot()
	if err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(filepath.Join(root, "resources", "icon.png"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	b := img.Bounds()
	if b.Dx() != canvas || b.Dy() != canvas {
		t.Fatalf("icon.png is %dx%d, want %dx%d", b.Dx(), b.Dy(), canvas, canvas)
	}
	// Transparent outer margin of the 1024 grid, opaque squircle interior.
	if a := alphaAt(img, 4, 4); a != 0 {
		t.Fatalf("corner alpha=%d, want 0", a)
	}
	if a := alphaAt(img, canvas/2, canvas/2); a < 250 {
		t.Fatalf("center alpha=%d, want opaque squircle", a)
	}
}

func alphaAt(img image.Image, x, y int) uint8 {
	_, _, _, a := img.At(x, y).RGBA()
	return uint8(a >> 8)
}
