//go:build darwin && !ios

package app

import "github.com/ebitengine/purego/objc"

// applyFontSmoothing sets this process's AppleFontSmoothing before MyGo
// starts its text engine. On removes the key so chrome follows the system
// (AppKit's default is on). Off writes 0. Terminal thickening is
// TermFont.Thicken, not this key.
func applyFontSmoothing(on bool) {
	defaults := objc.ID(objc.GetClass("NSUserDefaults")).Send(objc.RegisterName("standardUserDefaults"))
	if defaults == 0 {
		return
	}
	key := objc.ID(objc.GetClass("NSString")).Send(objc.RegisterName("stringWithUTF8String:"), "AppleFontSmoothing")
	if key == 0 {
		return
	}
	if on {
		defaults.Send(objc.RegisterName("removeObjectForKey:"), key)
		return
	}
	defaults.Send(objc.RegisterName("setInteger:forKey:"), 0, key)
}
