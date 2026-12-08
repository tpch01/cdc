// Package web embebe templates y estáticos para un binario autocontenido.
package web

import "embed"

//go:embed templates
var Templates embed.FS

//go:embed static/css/style.css static/js/htmx.min.js static/js/htmx-errors.js static/js/theme.js static/js/comment-links.js static/js/header.js
var Static embed.FS
