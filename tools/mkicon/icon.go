package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

const (
	assetBars      = "Bars.svg"
	assetCrosshair = "Crosshair.svg"
	assetCursor    = "Cursor.svg"
)

func writeIconDocument(root string) error {
	dir := filepath.Join(root, "resources", "AppIcon.icon")
	assets := filepath.Join(dir, "Assets")
	if err := os.MkdirAll(assets, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(assets, assetBars), barsSVG(), 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(assets, assetCrosshair), crosshairSVG(), 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(assets, assetCursor), cursorSVG(), 0o644); err != nil {
		return err
	}
	data, err := marshalIconJSON()
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "icon.json"), data, 0o644)
}

func marshalIconJSON() ([]byte, error) {
	doc := map[string]any{
		"fill-specializations": []appearanceSpec{
			{Value: linearFill(darkBgTop, darkBgBot)},
			{Appearance: "light", Value: linearFill(lightBgTop, lightBgBot)},
			{Appearance: "dark", Value: linearFill(darkBgTop, darkBgBot)},
		},
		"groups": []map[string]any{
			{
				"name": "Code",
				"layers": []map[string]any{
					{
						"name":       "Bars",
						"image-name": assetBars,
						"glass":      false,
						"fill-specializations": []appearanceSpec{
							{Value: solidFill(darkBars)},
							{Appearance: "light", Value: solidFill(lightBars)},
							{Appearance: "dark", Value: solidFill(darkBars)},
							{Appearance: "tinted", Value: solidNamed(tintedEtched)},
						},
						"opacity-specializations": []appearanceSpec{
							{Value: barOpacity},
							{Appearance: "light", Value: barOpacity},
							{Appearance: "dark", Value: barOpacity},
							{Appearance: "tinted", Value: tintedBarOp},
						},
					},
				},
				"shadow":       map[string]any{"kind": "none", "opacity": 0.5},
				"specular":     false,
				"translucency": map[string]any{"enabled": true, "value": 0.12},
			},
			{
				"name": "Chrome",
				"layers": []map[string]any{
					{
						"name":       "Crosshair",
						"image-name": assetCrosshair,
						"glass":      true,
						"fill-specializations": []appearanceSpec{
							{Value: linearFill(darkHair, darkCursor)},
							{Appearance: "light", Value: linearFill(lightHair, lightCursor)},
							{Appearance: "dark", Value: linearFill(darkHair, darkCursor)},
							{Appearance: "tinted", Value: solidNamed(tintedWhite)},
						},
					},
					{
						"name":       "Cursor",
						"image-name": assetCursor,
						"glass":      true,
						"fill-specializations": []appearanceSpec{
							{Value: solidFill(darkCursor)},
							{Appearance: "light", Value: solidFill(lightCursor)},
							{Appearance: "dark", Value: solidFill(darkCursor)},
							{Appearance: "tinted", Value: solidNamed(tintedWhite)},
						},
					},
				},
				"lighting":     "individual",
				"shadow":       map[string]any{"kind": "layer-color", "opacity": 0.35},
				"specular":     true,
				"translucency": map[string]any{"enabled": true, "value": 0.18},
			},
		},
		"supported-platforms": map[string]any{
			"squares": []string{"macOS"},
		},
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	if err := enc.Encode(doc); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func barsSVG() []byte {
	cx, cy := splitX*canvas, splitY*canvas
	r := barsD / 2 * canvas
	var b bytes.Buffer
	b.WriteString(svgHeader("Bars"))
	fmt.Fprintf(&b, `  <defs>
    <radialGradient id="fade" gradientUnits="userSpaceOnUse" cx="%.4f" cy="%.4f" r="%.4f">
      <stop offset="0" stop-color="#ffffff"/>
      <stop offset="0.50" stop-color="#d8d8d8"/>
      <stop offset="1" stop-color="#000000"/>
    </radialGradient>
    <mask id="rim" maskUnits="userSpaceOnUse" x="0" y="0" width="%d" height="%d">
      <rect width="%d" height="%d" fill="url(#fade)"/>
    </mask>
  </defs>
  <g fill="#ffffff" mask="url(#rim)">
`, cx, cy, r, canvas, canvas, canvas, canvas)
	h := barH * canvas
	for _, bar := range codeBars() {
		x := bar.x0 * canvas
		w := (bar.x1 - bar.x0) * canvas
		y := bar.y*canvas - h/2
		fmt.Fprintf(&b, `    <rect x="%.4f" y="%.4f" width="%.4f" height="%.4f"/>`+"\n", x, y, w, h)
	}
	b.WriteString("  </g>\n</svg>\n")
	return b.Bytes()
}

func crosshairSVG() []byte {
	cx, cy := splitX*canvas, splitY*canvas
	half := span / 2 * canvas
	w := hairW * canvas
	vx, vy := cx-w/2, cy-half
	hx, hy := cx-half, cy-w/2
	var b bytes.Buffer
	b.WriteString(svgHeader("Crosshair"))
	b.WriteString(`  <g fill="#ffffff">` + "\n")
	fmt.Fprintf(&b, `    <rect x="%.4f" y="%.4f" width="%.4f" height="%.4f"/>`+"\n", vx, vy, w, span*canvas)
	fmt.Fprintf(&b, `    <rect x="%.4f" y="%.4f" width="%.4f" height="%.4f"/>`+"\n", hx, hy, span*canvas, w)
	b.WriteString("  </g>\n</svg>\n")
	return b.Bytes()
}

func cursorSVG() []byte {
	s := cursorS * canvas
	x := cursorX*canvas - s/2
	y := cursorY*canvas - s/2
	var b bytes.Buffer
	b.WriteString(svgHeader("Cursor"))
	fmt.Fprintf(&b, `  <rect fill="#ffffff" x="%.4f" y="%.4f" width="%.4f" height="%.4f"/>`+"\n", x, y, s, s)
	b.WriteString("</svg>\n")
	return b.Bytes()
}

func svgHeader(title string) string {
	return fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<svg width="%d" height="%d" viewBox="0 0 %d %d" version="1.1" xmlns="http://www.w3.org/2000/svg">
  <title>%s</title>
`, canvas, canvas, canvas, canvas, title)
}
