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
		if u := Icon(name).Unsupported(); len(u) > 0 {
			t.Errorf("Icon(%q) uses unsupported SVG features: %v", name, u)
		}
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

func TestCodingAgents(t *testing.T) {
	for _, tc := range []struct {
		process, name, glyph string
	}{
		{"pi", "Pi Agent", "brand:pi"},
		{"grok", "Grok Build", "brand:grok-build"},
		{"agy", "Antigravity", "brand:antigravity"},
		{"antigravity", "Antigravity", "brand:antigravity"},
		{"antigravity-cli", "Antigravity", "brand:antigravity"},
		{"opencode", "OpenCode", "brand:opencode"},
	} {
		p := Of(tc.process)
		if p.Name != tc.name || p.Glyph != tc.glyph {
			t.Errorf("Of(%q) = name %q glyph %q, want name %q glyph %q", tc.process, p.Name, p.Glyph, tc.name, tc.glyph)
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
	// The About page opens the repository, so it shows the GitHub mark
	// though no program does.
	collect("brand:github")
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
