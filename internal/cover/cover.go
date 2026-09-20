// Package cover genera portadas SVG determinísticas para los posts.
package cover

import (
	"crypto/sha256"
	"fmt"
	"strings"
)

const (
	width  = 72
	height = 54
	cell   = 6
)

var palette = []string{"#2563EB", "#3B82F6", "#60A5FA", "#93C5FD", "#1D4ED8", "#BFDBFE"}

const svgHeader = `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" ` +
	`viewBox="0 0 %d %d" shape-rendering="crispEdges">`

// SVG devuelve una portada 12x9 celdas derivada del seed.
func SVG(seed string) string {
	h := sha256.Sum256([]byte(seed))
	var b strings.Builder
	fmt.Fprintf(&b, svgHeader, width, height, width, height)
	b.WriteString(`<rect width="100%" height="100%" fill="#EFF6FF"/>`)
	cols, rows := width/cell, height/cell
	for y := 0; y < rows; y++ {
		for x := 0; x < cols; x++ {
			i := y*cols + x
			if h[i%len(h)]%3 == 0 {
				continue
			}
			c := palette[int(h[(i+7)%len(h)])%len(palette)]
			fmt.Fprintf(&b, `<rect x="%d" y="%d" width="%d" height="%d" fill="%s"/>`,
				x*cell, y*cell, cell, cell, c)
		}
	}
	b.WriteString(`</svg>`)
	return b.String()
}
