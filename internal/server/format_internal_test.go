package server

import (
	"strings"
	"testing"
)

func TestFormatBodyEscapesHTML(t *testing.T) {
	got := string(formatBody(`<script>alert(1)</script> & "x"`))
	if strings.Contains(got, "<script>") {
		t.Fatalf("no debería contener HTML sin escapar: %s", got)
	}
	if !strings.Contains(got, "&lt;script&gt;") {
		t.Fatalf("debería escapar el tag: %s", got)
	}
}

func TestFormatBodyGreentext(t *testing.T) {
	got := string(formatBody("linea normal\n> en verde"))
	if !strings.Contains(got, `<span class="greentext">&gt; en verde</span>`) {
		t.Fatalf("la línea > debería ser greentext: %s", got)
	}
}

func TestFormatBodyQuotelink(t *testing.T) {
	got := string(formatBody("che >>123 mirá"))
	if !strings.Contains(got, `href="#c123"`) || !strings.Contains(got, `&gt;&gt;123`) {
		t.Fatalf(">>123 debería ser quotelink: %s", got)
	}
}

func TestFormatBodyQuoteWithScript(t *testing.T) {
	got := string(formatBody(">>12<script>alert(1)</script>"))
	if strings.Contains(got, "<script>") {
		t.Fatalf("no debería inyectar HTML: %s", got)
	}
	if !strings.Contains(got, `href="#c12"`) {
		t.Fatalf("debería linkificar solo los dígitos: %s", got)
	}
}

func TestRankThresholds(t *testing.T) {
	cases := []struct {
		karma int64
		name  string
		class string
	}{
		{0, "Novato", "rank-novato"},
		{10, "Aprendiz", "rank-novato"},
		{100, "Colaborador", "rank-colaborador"},
		{500, "Veterano", "rank-veterano"},
		{2000, "Leyenda", "rank-leyenda"},
	}
	for _, tc := range cases {
		if got := rankName(tc.karma); got != tc.name {
			t.Errorf("rankName(%d)=%q, esperaba %q", tc.karma, got, tc.name)
		}
		if got := rankClass(tc.karma); got != tc.class {
			t.Errorf("rankClass(%d)=%q, esperaba %q", tc.karma, got, tc.class)
		}
	}
}

func TestPaginationWindow(t *testing.T) {
	p := pagination(1, 100*int64(feedLimit), "/?tab=recientes")
	if p.TotalPages != 100 {
		t.Fatalf("TotalPages=%d, esperaba 100", p.TotalPages)
	}
	if p.PrevURL != "" {
		t.Fatalf("la página 1 no debería tener anterior: %q", p.PrevURL)
	}
	if p.NextURL == "" {
		t.Fatal("la página 1 debería tener siguiente")
	}
	if len(p.Links) == 0 || p.Links[0].Num != 1 || !p.Links[0].Current {
		t.Fatalf("links inesperados: %+v", p.Links)
	}
	last := p.Links[len(p.Links)-1]
	if last.Num != 100 {
		t.Fatalf("el último link debería ser 100: %+v", last)
	}
}
