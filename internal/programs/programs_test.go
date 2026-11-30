package programs

import (
	"io/fs"
	"strings"
	"testing"

	"github.com/johnny0x38e/gosthy/assets"
)

func TestCatalogIconsExist(t *testing.T) {
	seen := map[string]bool{}
	check := func(name string) {
		t.Helper()
		if name == "" || seen[name] {
			return
		}
		seen[name] = true
		Icon(name)
	}
	check(shellTile.Glyph)
	check(shellTile.TileGlyph)
	for proc, p := range catalog {
		check(p.Glyph)
		check(p.TileGlyph)
		if proc == "emacs" && p.Glyph != "file-code" {
			t.Errorf("emacs glyph = %q, want file-code (Lucide, not a brand SVG)", p.Glyph)
		}
	}
}

func TestBrandSVGsAreReferenced(t *testing.T) {
	used := map[string]bool{}
	collect := func(name string) {
		b, ok := strings.CutPrefix(name, "brand:")
		if ok {
			used[b+".svg"] = true
		}
	}
	for _, p := range catalog {
		collect(p.Glyph)
		collect(p.TileGlyph)
	}
	entries, err := fs.ReadDir(assets.FS, "brands")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".svg") {
			continue
		}
		if !used[e.Name()] {
			t.Errorf("unused brand SVG assets/brands/%s", e.Name())
		}
	}
	for name := range used {
		if _, err := assets.FS.ReadFile("brands/" + name); err != nil {
			t.Errorf("catalog references missing assets/brands/%s", name)
		}
	}
}
