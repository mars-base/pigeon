// Package web embeds the Pigeon single-page UI.
package web

import "embed"

//go:embed index.html app.js style.css favicon.svg
var FS embed.FS
