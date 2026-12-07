//go:build !darwin || ios

package app

// applyFontSmoothing does nothing where MyGo does not read
// AppleFontSmoothing.
func applyFontSmoothing(bool) {}
