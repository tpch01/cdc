package identicon

import (
	"crypto/sha256"
	"fmt"
	"strings"
)

const (
	bgColor  = "#FFF7EE"
	c1Color  = "#F4A259"
	c2Color  = "#E86A17"
	cellSize = 10
	gridSize = 5
)

const svgOpen = `<svg xmlns="http://www.w3.org/2000/svg" width="50" height="50" ` +
	`viewBox="0 0 50 50" shape-rendering="crispEdges">`

// IdenticonSVG genera un avatar 5x5 simétrico y determinístico a partir del nombre.
func IdenticonSVG(name string) string {
	h := sha256.Sum256([]byte(strings.ToLower(name)))
	var b strings.Builder
	b.WriteString(svgOpen)
	fmt.Fprintf(&b, `<rect width="50" height="50" fill="%s"/>`, bgColor)
	for y := 0; y < gridSize; y++ {
		for x := 0; x < (gridSize+1)/2; x++ {
			if h[y*gridSize+x]%3 == 0 {
				continue
			}
			color := c1Color
			if (x+y)%2 == 1 {
				color = c2Color
			}
			for _, mx := range []int{x, gridSize - 1 - x} {
				fmt.Fprintf(&b, `<rect x="%d" y="%d" width="%d" height="%d" fill="%s"/>`,
					mx*cellSize, y*cellSize, cellSize, cellSize, color)
			}
		}
	}
	b.WriteString(`</svg>`)
	return b.String()
}
