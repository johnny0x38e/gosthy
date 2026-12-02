//go:build !darwin && !windows && !linux

package app

import "errors"

func installUpdatePackage(string) error {
	return errors.New("automatic updates are not supported on this platform")
}
