// Package web embeds the Pigeon single-page UI.
package web

import "embed"

//go:embed index.html style.css favicon.svg app
var FS embed.FS
