//go:build !(darwin && !ios) && !windows && !(linux && !android)

package sysauth

const needsPassword = false

func available() error { return ErrUnavailable }

func authenticate(_ Request, done func(error)) { go done(ErrUnavailable) }
