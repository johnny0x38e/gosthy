package theme

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/egoist/mygo/plugins/terminal"
	"github.com/egoist/mygo/ui"
)

type Palette struct {
	Name  string
	Theme *terminal.Theme
}

type ImportedPalette struct {
	Palette
	DarkMode bool
}

// ImportedPalettes returns the readable themes saved by the import dialog.
func ImportedPalettes() []ImportedPalette {
	dir := LocalThemesDir()
	if dir == "" {
		return nil
	}
	darkDir := filepath.Join(dir, "dark")
	var palettes []ImportedPalette
	for _, path := range []string{dir, filepath.Join(dir, "light"), darkDir} {
		for _, name := range localThemeNames(path) {
			if th := readLocalTheme(localThemePath(path, name)); th != nil {
				palette := Palette{name, th}
				dark := path == darkDir || path == dir && palette.Dark()
				palettes = append(palettes, ImportedPalette{Palette: palette, DarkMode: dark})
			}
		}
	}
	return palettes
}

// ResolvePalette uses the default for the requested appearance when the stored theme is missing.
func ResolvePalette(name string, dark bool) Palette {
	switch name {
	case TermPaletteLight:
		return Palette{TermPaletteLight, LightTerm}
	case TermPaletteDark:
		return Palette{TermPaletteDark, DarkTerm}
	case "", TermPaletteFollow:
	default:
		if palette := readLocalTheme(importedThemePath(name)); palette != nil {
			return Palette{name, palette}
		}
		if palette, err := terminal.GhosttyTheme(name); err == nil {
			return Palette{name, palette}
		}
	}
	if dark {
		return Palette{TermPaletteDark, DarkTerm}
	}
	return Palette{TermPaletteLight, LightTerm}
}

// Dark reports the appearance that best matches the palette's background.
func (p Palette) Dark() bool { return IsDarkColor(p.Theme.Background) }

// IsDarkColor reports whether a surface color reads as dark.
func IsDarkColor(c ui.Color) bool {
	lum := 0.2126*float64(c.R) + 0.7152*float64(c.G) + 0.0722*float64(c.B)
	return lum < 128
}

func (p Palette) Colors() (background, foreground, selection, cursor ui.Color) {
	background, foreground = p.Theme.Background, p.Theme.Foreground
	selection, cursor = p.Theme.Selection, p.Theme.Cursor
	if selection.A == 0 {
		selection = foreground.Alpha(0.33)
	}
	if cursor.A == 0 {
		cursor = foreground
	}
	return
}

const (
	itermThemeExt   = ".itermcolors"
	ghosttyThemeExt = ".ghostty"
)

// LocalThemesDir is where imported themes live beside the app's sessions.
func LocalThemesDir() string {
	if dir := os.Getenv("GOSTHY_DIR"); dir != "" {
		return filepath.Join(dir, "themes")
	}
	return ""
}

// ImportThemeFile returns the name of a matching preset or saves a copy for
// the chosen appearance.
func ImportThemeFile(path string, dark bool) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	name := themeName(path)
	if name == "" {
		return "", fmt.Errorf("theme: %q has no name", path)
	}
	// The built-in palettes keep their names; the imported theme lives
	// beside them under another.
	switch name {
	case TermPaletteFollow, TermPaletteLight, TermPaletteDark:
		name += " (imported)"
	}
	ext := strings.ToLower(filepath.Ext(path))
	iterm := ext == ".itermcolors" || ext == ".iterm" || bytes.Contains(data, []byte("<plist"))
	saveExt := ghosttyThemeExt
	var parsed *terminal.Theme
	if iterm {
		parsed, err = ParseItermColors(data)
		saveExt = itermThemeExt
	} else {
		parsed, err = terminal.ParseGhosttyTheme(data)
	}
	if err != nil {
		return "", err
	}
	if !iterm && importedThemePath(name) == "" {
		if preset, err := terminal.GhosttyTheme(name); err == nil && *preset == *parsed {
			return name, nil
		}
	}
	dir := LocalThemesDir()
	if dir == "" {
		return "", fmt.Errorf("theme: no theme directory")
	}
	mode := "light"
	if dark {
		mode = "dark"
	}
	dir = filepath.Join(dir, mode)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	base := name
	presets := terminal.GhosttyThemes()
	for suffix := 2; ; suffix++ {
		if existing := localThemePath(dir, name); existing != "" {
			if current := readLocalTheme(existing); current != nil && *current == *parsed {
				return name, nil
			}
		} else if importedThemePath(name) == "" && !slices.ContainsFunc(presets, func(preset string) bool {
			return strings.EqualFold(name, preset)
		}) {
			break
		}
		name = fmt.Sprintf("%s (%d)", base, suffix)
	}
	if err := os.WriteFile(filepath.Join(dir, name+saveExt), data, 0o600); err != nil {
		return "", err
	}
	return name, nil
}

// themeName is the name a theme file shows in the palette list.
func themeName(path string) string {
	base := filepath.Base(path)
	name := strings.TrimSpace(strings.TrimSuffix(base, filepath.Ext(base)))
	name = strings.TrimLeft(name, ".")
	if name == "" {
		return ""
	}
	return name
}

// localThemeNames lists the imported themes, sorted.
func localThemeNames(dir string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	seen := map[string]bool{}
	var names []string
	for _, entry := range entries {
		if entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		switch strings.ToLower(filepath.Ext(entry.Name())) {
		case itermThemeExt, ghosttyThemeExt, ".theme", "":
		default:
			continue
		}
		name := strings.TrimSuffix(entry.Name(), filepath.Ext(entry.Name()))
		if name != "" && !seen[name] {
			seen[name] = true
			names = append(names, name)
		}
	}
	slices.Sort(names)
	return names
}

func readLocalTheme(path string) *terminal.Theme {
	if path == "" {
		return nil
	}
	if strings.EqualFold(filepath.Ext(path), itermThemeExt) {
		data, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		th, err := ParseItermColors(data)
		if err != nil {
			return nil
		}
		return th
	}
	th, err := terminal.GhosttyTheme(path)
	if err != nil {
		return nil
	}
	return th
}

// RemoveImportedTheme removes the copy saved by Gosthy.
func RemoveImportedTheme(name string) error {
	path := importedThemePath(name)
	if path == "" {
		return fmt.Errorf("theme: %q is not an imported theme", name)
	}
	dir := LocalThemesDir()
	rel, err := filepath.Rel(dir, path)
	if err != nil {
		return err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	removeErr := root.Remove(rel)
	closeErr := root.Close()
	if removeErr != nil {
		return removeErr
	}
	return closeErr
}

func importedThemePath(name string) string {
	dir := LocalThemesDir()
	if dir == "" || !filepath.IsLocal(name) || strings.HasPrefix(name, ".") || filepath.Base(name) != name {
		return ""
	}
	for _, path := range []string{dir, filepath.Join(dir, "light"), filepath.Join(dir, "dark")} {
		if file := localThemePath(path, name); file != "" {
			return file
		}
	}
	return ""
}

func localThemePath(dir, name string) string {
	for _, ext := range []string{itermThemeExt, ghosttyThemeExt, ".theme", ""} {
		path := filepath.Join(dir, name+ext)
		if st, err := os.Stat(path); err == nil && !st.IsDir() {
			return path
		}
	}
	return ""
}
