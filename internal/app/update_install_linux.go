//go:build linux

package app

import (
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

// installUpdatePackage asks the desktop's authentication agent for the
// package manager, or runs the per-user installer in a portable archive,
// then starts the new app.
func installUpdatePackage(download string, beforeReplace func()) error {
	lower := strings.ToLower(download)
	if beforeReplace != nil {
		beforeReplace()
	}
	var err error
	switch {
	case strings.HasSuffix(lower, ".deb"):
		err = run("pkexec", "dpkg", "-i", download)
	case strings.HasSuffix(lower, ".rpm"):
		if _, lookErr := exec.LookPath("dnf"); lookErr == nil {
			err = run("pkexec", "dnf", "-y", "install", download)
		} else {
			err = run("pkexec", "rpm", "-U", "--replacepkgs", download)
		}
	case strings.HasSuffix(lower, ".tar.gz"):
		err = installArchive(download)
	default:
		return fmt.Errorf("unexpected update package %q", filepath.Base(download))
	}
	if err != nil {
		return err
	}
	return launchUpdated()
}

func run(name string, args ...string) error {
	out, err := exec.Command(name, args...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s: %w: %s", name, err, strings.TrimSpace(string(out)))
	}
	return nil
}

func installArchive(download string) error {
	dir, err := os.MkdirTemp("", "gosthy-update-")
	if err != nil {
		return err
	}
	defer func() {
		if removeErr := os.RemoveAll(dir); removeErr != nil {
			log.Printf("removing the update directory: %v", removeErr)
		}
	}()
	if tarErr := run("tar", "-xzf", download, "-C", dir); tarErr != nil {
		return tarErr
	}
	var installer string
	walkErr := filepath.WalkDir(dir, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.IsDir() && entry.Name() == "install.sh" {
			installer = path
			return errors.New("found")
		}
		return nil
	})
	if installer == "" {
		if walkErr != nil && walkErr.Error() != "found" {
			return walkErr
		}
		return errors.New("the update has no install.sh")
	}
	cmd := exec.Command("sh", "install.sh")
	cmd.Dir = filepath.Dir(installer)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("install.sh: %w: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

func launchUpdated() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	candidates := []string{exe, filepath.Join(os.Getenv("HOME"), ".local", "bin", "gosthy"), "/usr/bin/gosthy"}
	for _, path := range candidates {
		if _, err := os.Stat(path); err != nil {
			continue
		}
		cmd := exec.Command(path)
		cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
		if err := cmd.Start(); err != nil {
			return err
		}
		return nil
	}
	return errors.New("could not find the updated Gosthy executable")
}
