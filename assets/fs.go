// Package assets embeds Gosthy's icons, brand marks, and fonts.
package assets

import "embed"

//go:embed icons/*.svg brands/*.svg fonts/*.ttf
var FS embed.FS
