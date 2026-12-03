//go:build !darwin || ios

package app

// applyFontSmoothing does nothing where MyGo does not use macOS font
// smoothing.
func applyFontSmoothing(bool) {}
