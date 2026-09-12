package http_test

import (
	"strings"
	"testing"

	apphttp "cdc/internal/http"
)

func TestIdenticonDeterministic(t *testing.T) {
	a := apphttp.IdenticonSVG("tomi")
	b := apphttp.IdenticonSVG("tomi")
	if a != b {
		t.Fatal("el identicon debe ser determinístico para el mismo nombre")
	}
}

func TestIdenticonDiffers(t *testing.T) {
	if apphttp.IdenticonSVG("tomi") == apphttp.IdenticonSVG("tomas") {
		t.Fatal("nombres distintos deberían dar identicons distintos")
	}
}

func TestIdenticonIsSVG(t *testing.T) {
	svg := apphttp.IdenticonSVG("tomi")
	if !strings.HasPrefix(svg, "<svg") || !strings.Contains(svg, "rect") {
		t.Fatalf("no parece un svg: %.80s", svg)
	}
}