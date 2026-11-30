package main

import "fmt"

// Geometry is expressed as fractions of the icon, identical for Light, Dark,
// and Clear/Tinted. The PNG fallback maps these onto the 824×824 macOS
// squircle inset in a 1024×1024 canvas. Icon Composer SVG assets use the
// full 1024×1024 artboard; the system applies the squircle mask.
const (
	canvas     = 1024
	squircle   = 824
	squircleIn = (canvas - squircle) / 2

	splitX  = 0.44 // vertical split, slightly left of center
	splitY  = 0.52 // horizontal split, slightly below center
	span    = 0.65 // crosshair length
	cursorS = 0.09 // block cursor size
	cursorX = 0.56
	cursorY = 0.40
	barsD   = 0.60 // code-skeleton circle diameter
	hairW   = 0.028
	barH    = 0.015
)

// Dark / Light fills. Tinted / Clear is derived by Icon Composer from white
// layers with Liquid Glass enabled.
const (
	darkBgTop    = 0x141517
	darkBgBot    = 0x0e0f10
	darkHair     = 0xa6ff2e
	darkCursor   = 0xb4ff39
	darkBars     = 0x4d5c34
	lightBgTop   = 0xf5f5f3
	lightBgBot   = 0xeaeae6
	lightHair    = 0x137333
	lightCursor  = 0x0f6b2f
	lightBars    = 0x8fa897
	barOpacity   = 0.42
	tintedBarOp  = 0.22
	tintedWhite  = "extended-gray:1.00000,1.00000"
	tintedEtched = "extended-gray:0.88000,1.00000"
)

type bar struct {
	y, x0, x1 float64
}

// codeBars is a compact cluster of thin horizontal skeleton lines, centered
// on the crosshair intersection and kept clear of the block cursor.
func codeBars() []bar {
	return []bar{
		{0.270, 0.220, 0.405},
		{0.310, 0.220, 0.372},
		{0.350, 0.235, 0.412},
		{0.390, 0.220, 0.358},
		{0.430, 0.220, 0.398},
		{0.470, 0.235, 0.385},
		{0.490, 0.220, 0.410},
		{0.550, 0.220, 0.400},
		{0.575, 0.220, 0.408},
		{0.615, 0.220, 0.350},
		{0.655, 0.235, 0.400},
		{0.695, 0.220, 0.368},
		{0.735, 0.220, 0.392},
		{0.270, 0.475, 0.630},
		{0.310, 0.475, 0.580},
		{0.470, 0.475, 0.655},
		{0.490, 0.475, 0.640},
		{0.550, 0.475, 0.590},
		{0.575, 0.475, 0.605},
		{0.615, 0.475, 0.668},
		{0.655, 0.475, 0.555},
		{0.695, 0.475, 0.640},
		{0.735, 0.475, 0.590},
	}
}

func srgb(hex uint32) string {
	r := float64(hex>>16&0xff) / 255
	g := float64(hex>>8&0xff) / 255
	b := float64(hex&0xff) / 255
	return fmt.Sprintf("srgb:%.5f,%.5f,%.5f,1.00000", r, g, b)
}

func hexRGB(hex uint32) (r, g, b uint8) {
	return uint8(hex >> 16), uint8(hex >> 8), uint8(hex)
}

func linearFill(a, b uint32) map[string]any {
	return map[string]any{"linear-gradient": []string{srgb(a), srgb(b)}}
}

func solidFill(hex uint32) map[string]any {
	return map[string]any{"solid": srgb(hex)}
}

func solidNamed(s string) map[string]any {
	return map[string]any{"solid": s}
}

type appearanceSpec struct {
	Appearance string `json:"appearance,omitempty"`
	Value      any    `json:"value"`
}
