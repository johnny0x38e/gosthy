//go:build darwin && !ios

package app

import (
	"github.com/ebitengine/purego/objc"
	"github.com/egoist/mygo"
)

type nsRect struct{ X, Y, W, H float64 }

var (
	standardWindowButton = objc.RegisterName("standardWindowButton:")
	superview            = objc.RegisterName("superview")
	viewFrame            = objc.RegisterName("frame")
	setViewFrame         = objc.RegisterName("setFrame:")
	setPostsFrameChanged = objc.RegisterName("setPostsFrameChangedNotifications:")
	defaultCenter        = objc.RegisterName("defaultCenter")
	addFrameObserver     = objc.RegisterName("addObserverForName:object:queue:usingBlock:")
	removeObserver       = objc.RegisterName("removeObserver:")
	stringWithUTF8String = objc.RegisterName("stringWithUTF8String:")
)

func watchMainTrafficLights(win *mygo.Window) { watchTrafficLights(win, mainChromeH) }

func watchSettingsTrafficLights(win *mygo.Window) {
	watchTrafficLights(win, func() float32 { return titleH })
}

func watchTrafficLights(win *mygo.Window, chromeHeight func() float32) {
	center := objc.ID(objc.GetClass("NSNotificationCenter")).Send(defaultCenter)
	var observers []objc.ID
	stop := func() {
		for _, observer := range observers {
			center.Send(removeObserver, observer)
		}
		observers = nil
	}
	watch := func() {
		stop()
		_, closeButton, titleBar := trafficLightViews(win)
		if titleBar == 0 {
			return
		}
		// AppKit and MyGo relayout these views after appearance changes.
		// Apply the current position after those frame changes finish.
		pending := false
		changed := objc.NewBlock(func(objc.Block, objc.ID) {
			if pending {
				return
			}
			pending = true
			win.Update(func() {
				syncTrafficLights(win, chromeHeight())
				pending = false
			})
		})
		defer changed.Release()
		name := objc.ID(objc.GetClass("NSString")).Send(stringWithUTF8String, "NSViewFrameDidChangeNotification")
		for _, view := range []objc.ID{titleBar, closeButton} {
			view.Send(setPostsFrameChanged, true)
			observers = append(observers, center.Send(addFrameObserver, name, view, objc.ID(0), changed))
		}
		syncTrafficLights(win, chromeHeight())
	}
	win.OnShow(watch)
	win.OnLeaveFullScreen(watch)
	win.OnClosed(stop)
	// The initial TrafficLightPosition is whole points; apply the measured
	// fraction before MyGo lays the title bar out again.
	watch()
}

func trafficLightViews(win *mygo.Window) (window, closeButton, titleBar objc.ID) {
	if win == nil || win.IsFullScreen() {
		return
	}
	window = objc.ID(win.NativeHandle())
	closeButton = window.Send(standardWindowButton, uintptr(0))
	titleBar = closeButton.Send(superview).Send(superview)
	return
}

// MyGo takes TrafficLightPosition at creation. Move the native buttons on
// the main thread when the height of the top row changes.
func syncMainTrafficLights(win *mygo.Window) {
	syncTrafficLights(win, mainChromeH())
}

func syncTrafficLights(win *mygo.Window, chromeHeight float32) {
	window, _, titleBar := trafficLightViews(win)
	if titleBar == 0 {
		return
	}
	windowFrame := objc.Send[nsRect](window, viewFrame)
	barFrame := objc.Send[nsRect](titleBar, viewFrame)
	height := float64(chromeHeight)
	if barFrame.Y != windowFrame.H-height || barFrame.H != height {
		barFrame.Y, barFrame.H = windowFrame.H-height, height
		titleBar.Send(setViewFrame, barFrame)
	}
	for i := range uintptr(3) {
		button := window.Send(standardWindowButton, i)
		if button != 0 {
			frame := objc.Send[nsRect](button, viewFrame)
			// The button's origin is measured from the title bar's bottom.
			y := float64(chromeHeight) - float64(trafficLightY(chromeHeight, float32(frame.H))) - frame.H
			if frame.Y != y {
				frame.Y = y
				button.Send(setViewFrame, frame)
			}
		}
	}
}
