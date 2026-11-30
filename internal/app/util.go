package app

import "os"

// ignore discards an error from a best-effort call.
func ignore(error) {}

func homeDir() string {
	home, err := os.UserHomeDir()
	ignore(err)
	return home
}
