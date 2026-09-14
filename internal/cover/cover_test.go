package cover_test

import (
	"strings"
	"testing"

	"cdc/internal/cover"
)

func TestCoverDeterministic(t *testing.T) {
	if cover.SVG("15") != cover.SVG("15") {
		t.Fatal("la portada debe ser determinística para el mismo seed")
	}
}

func TestCoverDiffers(t *testing.T) {
	if cover.SVG("15") == cover.SVG("16") {
		t.Fatal("seeds distintos deberían dar portadas distintas")
	}
}

func TestCoverIsSVG(t *testing.T) {
	svg := cover.SVG("15")
	if !strings.HasPrefix(svg, "<svg") || !strings.Contains(svg, "rect") {
		t.Fatalf("no parece un svg: %.80s", svg)
	}
}
