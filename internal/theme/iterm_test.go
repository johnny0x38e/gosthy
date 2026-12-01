package theme

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/plugins/terminal"
	"github.com/egoist/mygo/ui"
)

const sampleIterm = `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>Background Color</key>
	<dict>
		<key>Alpha Component</key><real>1</real>
		<key>Blue Component</key><real>0.2</real>
		<key>Green Component</key><real>0.1</real>
		<key>Red Component</key><real>0.05</real>
	</dict>
	<key>Foreground Color</key>
	<dict>
		<key>Blue Component</key><real>0.9</real>
		<key>Green Component</key><real>0.8</real>
		<key>Red Component</key><real>0.7</real>
	</dict>
	<key>Ansi 1 Color</key>
	<dict>
		<key>Blue Component</key><real>0</real>
		<key>Green Component</key><real>0</real>
		<key>Red Component</key><real>1</real>
	</dict>
	<key>Selection Color</key>
	<dict>
		<key>Alpha Component</key><real>0.3</real>
		<key>Blue Component</key><real>1</real>
		<key>Green Component</key><real>0</real>
		<key>Red Component</key><real>0</real>
	</dict>
</dict>
</plist>`

func TestParseItermColors(t *testing.T) {
	th, err := ParseItermColors([]byte(sampleIterm))
	if err != nil {
		t.Fatal(err)
	}
	if th.Background != ui.RGB(13, 26, 51) {
		t.Errorf("background %v, want #0d1a33", th.Background)
	}
	if th.Foreground != ui.RGB(179, 204, 230) {
		t.Errorf("foreground %v, want #b3cce6", th.Foreground)
	}
	if th.Palette[1] != ui.RGB(255, 0, 0) {
		t.Errorf("Ansi 1 %v, want red", th.Palette[1])
	}
	if th.Palette[2] != terminal.DarkTheme().Palette[2] {
		t.Error("a palette entry the theme leaves out should follow the dark base")
	}
	if th.Selection.A < 60 || th.Selection.A > 100 {
		t.Errorf("selection alpha %d, want about 0.3", th.Selection.A)
	}
	if _, err := ParseItermColors([]byte("not a plist")); err == nil {
		t.Error("a file that is no plist should fail")
	}
}

func TestImportThemes(t *testing.T) {
	t.Setenv("GOSTHY_DIR", t.TempDir())
	src := filepath.Join(t.TempDir(), "Sample.itermcolors")
	if err := os.WriteFile(src, []byte(sampleIterm), 0o600); err != nil {
		t.Fatal(err)
	}
	name, err := ImportThemeFile(src, false)
	if err != nil {
		t.Fatal(err)
	}
	if name != "Sample" {
		t.Fatalf("imported as %q, want Sample", name)
	}
	if !slices.ContainsFunc(ImportedPalettes(), func(p ImportedPalette) bool {
		return p.Name == "Sample" && !p.DarkMode
	}) {
		t.Error("the imported palettes lack Sample")
	}
	if p := ResolvePalette(name, false); p.Theme.Background != ui.RGB(13, 26, 51) {
		t.Errorf("imported iTerm2 theme %q: %v", p.Name, p.Theme)
	}

	ghostty := filepath.Join(t.TempDir(), "Forest")
	data := []byte("background = #102030\nforeground = #e0e0e0\npalette = 0=#112233\n")
	if err = os.WriteFile(ghostty, data, 0o600); err != nil {
		t.Fatal(err)
	}
	name, err = ImportThemeFile(ghostty, true)
	if err != nil {
		t.Fatal(err)
	}
	if p := ResolvePalette(name, true); p.Theme.Background != ui.RGB(0x10, 0x20, 0x30) {
		t.Errorf("imported Ghostty theme %q: %v", p.Name, p.Theme)
	}

	bad := filepath.Join(t.TempDir(), "Broken.itermcolors")
	if err := os.WriteFile(bad, []byte("nothing here"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := ImportThemeFile(bad, false); err == nil {
		t.Error("a file that is neither theme should fail")
	}
	if importedThemePath("../escape") != "" || importedThemePath(".") != "" {
		t.Error("theme names must not leave the local themes directory")
	}
	if err := RemoveImportedTheme("Sample"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(src); err != nil {
		t.Fatalf("removing the imported copy affected the source: %v", err)
	}
	if p := ResolvePalette("Sample", false); p.Name != TermPaletteLight {
		t.Errorf("removed theme still resolves to %q", p.Name)
	}
	if !slices.ContainsFunc(ImportedPalettes(), func(p ImportedPalette) bool {
		return p.Name == "Forest" && p.DarkMode
	}) {
		t.Error("removing a light-mode import affected the dark-mode import")
	}

}

func TestImportGhosttyPresetWithoutDuplicate(t *testing.T) {
	t.Setenv("GOSTHY_DIR", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	preset, presetErr := terminal.GhosttyTheme("Afterglow")
	if presetErr != nil {
		t.Fatal(presetErr)
	}
	var contents strings.Builder
	for key, color := range map[string]ui.Color{
		"background": preset.Background, "foreground": preset.Foreground,
		"cursor-color": preset.Cursor, "cursor-text": preset.CursorText,
		"selection-background": preset.Selection, "selection-foreground": preset.SelectionText,
	} {
		fmt.Fprintf(&contents, "%s = #%02x%02x%02x\n", key, color.R, color.G, color.B)
	}
	for i, color := range preset.Palette {
		fmt.Fprintf(&contents, "palette = %d=#%02x%02x%02x\n", i, color.R, color.G, color.B)
	}
	path := filepath.Join(t.TempDir(), "Afterglow")
	if err := os.WriteFile(path, []byte(contents.String()), 0o600); err != nil {
		t.Fatal(err)
	}
	if name, err := ImportThemeFile(path, true); err != nil || name != "Afterglow" || len(ImportedPalettes()) != 0 {
		t.Fatalf("matching preset: name %q, err %v, custom themes %v", name, err, ImportedPalettes())
	}

	contents.WriteString("background = #29343f\n")
	if err := os.WriteFile(path, []byte(contents.String()), 0o600); err != nil {
		t.Fatal(err)
	}
	first, err := ImportThemeFile(path, true)
	if err != nil || first == "Afterglow" {
		t.Fatalf("modified preset should be saved as custom: name %q, err %v", first, err)
	}
	again, repeatErr := ImportThemeFile(path, true)
	if repeatErr != nil || again != first || len(ImportedPalettes()) != 1 {
		t.Fatalf("repeat import: first %q, again %q, err %v, custom themes %v",
			first, again, repeatErr, ImportedPalettes())
	}
	if got := ResolvePalette(first, true).Theme.Background; got != ui.Hex("#29343f") {
		t.Errorf("modified preset background = %v", got)
	}
}
