//go:build darwin && !ios

package app

import "github.com/ebitengine/purego/objc"

// applyFontSmoothing sets macOS font smoothing for this process before MyGo
// starts its text engine. MyGo reads AppleFontSmoothing from the app's
// NSUserDefaults; without that key, AppKit's default is on.
func applyFontSmoothing(on bool) {
	defaults := objc.ID(objc.GetClass("NSUserDefaults")).Send(objc.RegisterName("standardUserDefaults"))
	if defaults == 0 {
		return
	}
	key := objc.ID(objc.GetClass("NSString")).Send(objc.RegisterName("stringWithUTF8String:"), "AppleFontSmoothing")
	if key == 0 {
		return
	}
	value := 0
	if on {
		value = 1
	}
	defaults.Send(objc.RegisterName("setInteger:forKey:"), value, key)
}
