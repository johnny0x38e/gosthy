package theme

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"math"
	"strings"

	"github.com/egoist/mygo/plugins/terminal"
	"github.com/egoist/mygo/ui"
)

// ParseItermColors reads an iTerm2 .itermcolors theme: the colors of its
// "Ansi 0 Color" to "Ansi 15 Color" entries, its background, foreground,
// cursor and selection. Colors the file leaves out follow the light or dark
// Gosthy terminal theme, as the file's background is light or dark.
func ParseItermColors(data []byte) (*terminal.Theme, error) {
	values, err := parseItermPlist(data)
	if err != nil {
		return nil, err
	}
	color := func(key string) (ui.Color, bool) {
		return plistColor(values[key])
	}
	background, hasBackground := color("Background Color")
	base := terminal.DarkTheme()
	if hasBackground && !IsDarkColor(background) {
		base = terminal.LightTheme()
	}
	th := &terminal.Theme{
		Foreground: base.Foreground, Background: base.Background,
		Cursor: base.Cursor, CursorText: base.CursorText,
		Selection: base.Selection, SelectionText: base.SelectionText,
		Search: base.Search, SearchText: base.SearchText,
		SearchSelected: base.SearchSelected, SearchSelectedText: base.SearchSelectedText,
		Palette: base.Palette,
	}
	if c, ok := color("Foreground Color"); ok {
		th.Foreground = c
	}
	if hasBackground {
		th.Background = background
	}
	if c, ok := color("Cursor Color"); ok {
		th.Cursor = c
	}
	if c, ok := color("Cursor Text Color"); ok {
		th.CursorText = c
	}
	if c, ok := color("Selection Color"); ok {
		th.Selection = c
	}
	if c, ok := color("Selected Text Color"); ok {
		th.SelectionText = c
	}
	for i := range th.Palette {
		if c, ok := color(fmt.Sprintf("Ansi %d Color", i)); ok {
			th.Palette[i] = c
		}
	}
	return th, nil
}

// parseItermPlist decodes the plist's root dictionary.
func parseItermPlist(data []byte) (map[string]any, error) {
	dec := xml.NewDecoder(bytes.NewReader(data))
	for {
		tok, err := dec.Token()
		if errors.Is(err, io.EOF) {
			return nil, errors.New("theme: no plist dictionary")
		}
		if err != nil {
			return nil, fmt.Errorf("theme: reading the iTerm2 theme: %w", err)
		}
		if start, ok := tok.(xml.StartElement); ok && start.Name.Local == "dict" {
			return parseItermDict(dec, start)
		}
	}
}

// parseItermDict reads alternating keys and values until the dictionary's
// end tag.
func parseItermDict(dec *xml.Decoder, start xml.StartElement) (map[string]any, error) {
	dict := map[string]any{}
	key := ""
	for {
		tok, err := dec.Token()
		if errors.Is(err, io.EOF) {
			return nil, errors.New("theme: the plist dictionary ends nowhere")
		}
		if err != nil {
			return nil, fmt.Errorf("theme: reading the plist: %w", err)
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "key":
				var name string
				if err := dec.DecodeElement(&name, &t); err != nil {
					return nil, fmt.Errorf("theme: reading a plist key: %w", err)
				}
				key = name
			case "dict":
				value, err := parseItermDict(dec, t)
				if err != nil {
					return nil, err
				}
				if key != "" {
					dict[key] = value
					key = ""
				}
			case "real":
				var value float64
				if err := dec.DecodeElement(&value, &t); err != nil {
					return nil, fmt.Errorf("theme: reading a number: %w", err)
				}
				if key != "" {
					dict[key] = value
					key = ""
				}
			case "integer":
				var value int64
				if err := dec.DecodeElement(&value, &t); err != nil {
					return nil, fmt.Errorf("theme: reading an integer: %w", err)
				}
				if key != "" {
					dict[key] = value
					key = ""
				}
			case "string":
				var value string
				if err := dec.DecodeElement(&value, &t); err != nil {
					return nil, fmt.Errorf("theme: reading a string: %w", err)
				}
				if key != "" {
					dict[key] = value
					key = ""
				}
			case "true":
				if key != "" {
					dict[key] = true
					key = ""
				}
			case "false":
				if key != "" {
					dict[key] = false
					key = ""
				}
			default:
				if err := dec.Skip(); err != nil {
					return nil, fmt.Errorf("theme: skipping %s: %w", t.Name.Local, err)
				}
			}
		case xml.EndElement:
			if t.Name == start.Name {
				return dict, nil
			}
		}
	}
}

// plistColor reads a color dictionary's components, between 0 and 1.
func plistColor(value any) (ui.Color, bool) {
	dict, ok := value.(map[string]any)
	if !ok {
		return ui.Color{}, false
	}
	red, ok := plistComponent(dict, "Red Component")
	if !ok {
		return ui.Color{}, false
	}
	green, ok := plistComponent(dict, "Green Component")
	if !ok {
		return ui.Color{}, false
	}
	blue, ok := plistComponent(dict, "Blue Component")
	if !ok {
		return ui.Color{}, false
	}
	alpha := 1.0
	if a, ok := plistComponent(dict, "Alpha Component"); ok {
		alpha = a
	}
	return ui.RGBA(componentByte(red), componentByte(green), componentByte(blue),
		float32(math.Min(math.Max(alpha, 0), 1))), true
}

func plistComponent(dict map[string]any, name string) (float64, bool) {
	for key, value := range dict {
		if !strings.EqualFold(key, name) {
			continue
		}
		switch n := value.(type) {
		case float64:
			return n, true
		case int64:
			return float64(n), true
		}
	}
	return 0, false
}

func componentByte(v float64) uint8 {
	return uint8(math.Round(math.Min(math.Max(v, 0), 1) * 255))
}
