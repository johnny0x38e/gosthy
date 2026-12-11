//go:build darwin

package app

import (
	"strconv"
	"strings"
	"sync"
	"syscall"
)

// systemIconVariants reports that macOS draws the app icon in the system's own
// light, dark, and tinted styles. macOS 26 and later read those variants from
// the bundle's asset catalog; older releases show one .icns in every
// appearance, so the app has to supply its own icon there.
func systemIconVariants() bool { return iconVariants() }

// iconVariants is read once: the OS version does not change while Gosthy
// runs, and the answer is asked for on every build.
var iconVariants = sync.OnceValue(func() bool {
	version, err := syscall.Sysctl("kern.osproductversion")
	if err != nil {
		return false
	}
	major, _, _ := strings.Cut(version, ".")
	n, err := strconv.Atoi(major)
	return err == nil && n >= 26
})
