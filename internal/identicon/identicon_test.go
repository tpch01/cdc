package identicon_test

import (
	"strings"
	"testing"

	"cdc/internal/identicon"
)

func TestIdenticonDeterministic(t *testing.T) {
	a := identicon.IdenticonSVG("tomi")
	b := identicon.IdenticonSVG("tomi")
	if a != b {
		t.Fatal("el identicon debe ser determinístico para el mismo nombre")
	}
}

func TestIdenticonDiffers(t *testing.T) {
	if identicon.IdenticonSVG("tomi") == identicon.IdenticonSVG("tomas") {
		t.Fatal("nombres distintos deberían dar identicons distintos")
	}
}

func TestIdenticonIsSVG(t *testing.T) {
	svg := identicon.IdenticonSVG("tomi")
	if !strings.HasPrefix(svg, "<svg") || !strings.Contains(svg, "rect") {
		t.Fatalf("no parece un svg: %.80s", svg)
	}
}
