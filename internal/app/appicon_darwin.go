//go:build darwin

package app

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
)

// systemIconVariants reports that the Dock draws Gosthy's own light, dark, and
// tinted icons. That needs macOS 26 and later, and a bundle an asset catalog
// was compiled into: a development build and any other macOS show the one
// .icns a build packages, whatever the appearance.
func systemIconVariants() bool { return iconVariants() }

var iconVariants = sync.OnceValue(func() bool {
	version, err := syscall.Sysctl("kern.osproductversion")
	if err != nil {
		return false
	}
	major, _, _ := strings.Cut(version, ".")
	n, err := strconv.Atoi(major)
	if err != nil || n < 26 {
		return false
	}
	exe, err := os.Executable()
	if err != nil {
		return false
	}
	// .app/Contents/MacOS/Gosthy → .app/Contents/Resources/Assets.car
	_, err = os.Stat(filepath.Join(filepath.Dir(exe), "..", "Resources", "Assets.car"))
	return err == nil
})
