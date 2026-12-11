//go:build !darwin

package app

// systemIconVariants reports that the platform draws its own light and dark app
// icons. Windows and Linux show the one icon the build packaged in every
// appearance, so the app replaces it at runtime instead.
func systemIconVariants() bool { return false }
