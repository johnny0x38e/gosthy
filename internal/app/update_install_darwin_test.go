//go:build darwin

package app

import "testing"

func TestAppBundle(t *testing.T) {
	for _, tc := range []struct {
		exe, want string
		ok        bool
	}{
		{"/Applications/Gosthy.app/Contents/MacOS/Gosthy", "/Applications/Gosthy.app", true},
		{"/Users/me/build/Gosthy.app/Contents/MacOS/Gosthy", "/Users/me/build/Gosthy.app", true},
		{"/usr/local/bin/gosthy", "", false},
		{"/Applications/Gosthy.app/Contents/MacOS/helper/Gosthy", "/Applications/Gosthy.app", true},
	} {
		got, ok := appBundle(tc.exe)
		if got != tc.want || ok != tc.ok {
			t.Errorf("appBundle(%q) = %q, %v; want %q, %v", tc.exe, got, ok, tc.want, tc.ok)
		}
	}
}
