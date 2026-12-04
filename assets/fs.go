// Package assets embeds Gosthy's icons, brand marks, fonts, and app icons.
package assets

import "embed"

//go:embed icons/*.svg brands/*.svg fonts/*.ttf app-icon/*.png
var FS embed.FS
