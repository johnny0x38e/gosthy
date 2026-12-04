//go:build darwin

package app

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// appBundle returns the nearest .app ancestor of exe. A macOS bundle lays out
// its executable as Gosthy.app/Contents/MacOS/Gosthy.
func appBundle(exe string) (string, bool) {
	for dir := filepath.Dir(exe); ; dir = filepath.Dir(dir) {
		if strings.HasSuffix(dir, ".app") {
			return dir, true
		}
		if parent := filepath.Dir(dir); parent == dir {
			return "", false
		}
	}
}

// installUpdatePackage mounts the downloaded disk image, stages the new app
// bundle, calls beforeReplace to stop the session server, replaces the running
// bundle, and opens the new one. The caller quits this process after it returns.
func installUpdatePackage(download string, beforeReplace func()) error {
	if !strings.HasSuffix(strings.ToLower(download), ".dmg") {
		return fmt.Errorf("unexpected update package %q", filepath.Base(download))
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if resolved, linkErr := filepath.EvalSymlinks(exe); linkErr == nil {
		exe = resolved
	}
	bundle, ok := appBundle(exe)
	if !ok {
		return fmt.Errorf("Gosthy is not running from an app bundle: %s", exe)
	}
	mount, err := os.MkdirTemp("", "gosthy-update-")
	if err != nil {
		return err
	}
	defer func() {
		if err := os.RemoveAll(mount); err != nil {
			log.Printf("removing the update mount directory: %v", err)
		}
	}()
	if out, err := exec.Command("hdiutil", "attach", download, "-nobrowse", "-readonly", "-mountpoint", mount).
		CombinedOutput(); err != nil {
		return fmt.Errorf("mounting the update: %w: %s", err, strings.TrimSpace(string(out)))
	}
	defer func() {
		if out, err := exec.Command("hdiutil", "detach", mount, "-force").CombinedOutput(); err != nil {
			log.Printf("detaching the update image: %v: %s", err, strings.TrimSpace(string(out)))
		}
	}()
	source := filepath.Join(mount, "Gosthy.app")
	if st, err := os.Stat(source); err != nil || !st.IsDir() {
		return fmt.Errorf("the update has no Gosthy.app: %w", err)
	}
	staged := bundle + ".update"
	backup := bundle + ".old"
	if err := os.RemoveAll(staged); err != nil {
		return err
	}
	if err := os.RemoveAll(backup); err != nil {
		return err
	}
	if out, err := exec.Command("/usr/bin/ditto", source, staged).CombinedOutput(); err != nil {
		return fmt.Errorf("copying the update: %w: %s", err, strings.TrimSpace(string(out)))
	}
	if beforeReplace != nil {
		beforeReplace()
	}
	if err := os.Rename(bundle, backup); err != nil {
		return fmt.Errorf("moving the running app aside: %w", err)
	}
	if err := os.Rename(staged, bundle); err != nil {
		if rollbackErr := os.Rename(backup, bundle); rollbackErr != nil {
			log.Printf("restoring the old app: %v", rollbackErr)
		}
		return fmt.Errorf("installing the update: %w", err)
	}
	if err := os.RemoveAll(backup); err != nil {
		log.Printf("removing the old app bundle: %v", err)
	}
	if out, err := exec.Command("/usr/bin/open", "-n", bundle).CombinedOutput(); err != nil {
		return fmt.Errorf("opening the updated app: %w: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}
