//go:build darwin && !ios

package sysauth

import (
	"fmt"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

// macOS confirms the user with LocalAuthentication's
// LAPolicyDeviceOwnerAuthentication: Touch ID or an Apple Watch where the
// Mac has one, and the login password otherwise, in the system's own
// sheet.
const needsPassword = false

const (
	laPolicyDeviceOwnerAuthentication = 2
	// LAError codes for a prompt that went away unanswered.
	laErrorUserCancel   = -2
	laErrorSystemCancel = -4
	laErrorAppCancel    = -9
)

var (
	selAlloc          = objc.RegisterName("alloc")
	selInit           = objc.RegisterName("init")
	selRelease        = objc.RegisterName("release")
	selCanEvaluate    = objc.RegisterName("canEvaluatePolicy:error:")
	selEvaluate       = objc.RegisterName("evaluatePolicy:localizedReason:reply:")
	selCode           = objc.RegisterName("code")
	selDescription    = objc.RegisterName("localizedDescription")
	selUTF8String     = objc.RegisterName("UTF8String")
	selStringWithUTF8 = objc.RegisterName("stringWithUTF8String:")
)

var loadFramework = sync.OnceValue(func() error {
	const path = "/System/Library/Frameworks/LocalAuthentication.framework/LocalAuthentication"
	if _, err := purego.Dlopen(path, purego.RTLD_NOW|purego.RTLD_GLOBAL); err != nil {
		return fmt.Errorf("%w: %w", ErrUnavailable, err)
	}
	if objc.GetClass("LAContext") == 0 {
		return fmt.Errorf("%w: LAContext is missing", ErrUnavailable)
	}
	return nil
})

func newContext() objc.ID {
	return objc.ID(objc.GetClass("LAContext")).Send(selAlloc).Send(selInit)
}

func available() error {
	if err := loadFramework(); err != nil {
		return err
	}
	ctx := newContext()
	defer ctx.Send(selRelease)
	var nsErr objc.ID
	if !objc.Send[bool](ctx, selCanEvaluate, laPolicyDeviceOwnerAuthentication, unsafe.Pointer(&nsErr)) {
		return fmt.Errorf("%w: %s", ErrUnavailable, describe(nsErr))
	}
	return nil
}

func authenticate(req Request, done func(error)) {
	if err := loadFramework(); err != nil {
		go done(err)
		return
	}
	ctx := newContext()
	reason := objc.ID(objc.GetClass("NSString")).Send(selStringWithUTF8, req.Reason)
	// LocalAuthentication calls the reply once, on a queue of its own,
	// and keeps its copy of the block until then.
	reply := objc.NewBlock(func(_ objc.Block, ok bool, nsErr objc.ID) {
		var err error
		if !ok {
			switch code := objc.Send[int](nsErr, selCode); code {
			case laErrorUserCancel, laErrorSystemCancel, laErrorAppCancel:
				err = ErrCanceled
			default:
				err = fmt.Errorf("%w: %s", ErrFailed, describe(nsErr))
			}
		}
		ctx.Send(selRelease)
		done(err)
	})
	ctx.Send(selEvaluate, laPolicyDeviceOwnerAuthentication, reason, reply)
	reply.Release()
}

// describe returns an NSError's localized description.
func describe(nsErr objc.ID) string {
	if nsErr == 0 {
		return "unknown error"
	}
	desc := nsErr.Send(selDescription)
	if desc == 0 {
		return "unknown error"
	}
	return objc.Send[string](desc, selUTF8String)
}
