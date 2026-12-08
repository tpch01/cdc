package server

import (
	"fmt"
	"strings"
	"testing"
	"time"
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

func TestFormatBodyIn(t *testing.T) {
	got := string(formatBodyIn(42, "che >>7 mirá"))
	if !strings.Contains(got, `href="/posts/42?comentario=7#c7"`) {
		t.Fatalf("el quotelink debería apuntar al post: %s", got)
	}
	if got := string(formatBody("che >>7 mirá")); !strings.Contains(got, `href="#c7"`) {
		t.Fatalf("formatBody debería conservar el ancla local: %s", got)
	}
	if got := string(formatBodyIn(42, ">>7<script>alert(1)</script>")); strings.Contains(got, "<script>") {
		t.Fatalf("no debería inyectar HTML: %s", got)
	}
}

func TestRankThresholds(t *testing.T) {
	cases := []struct {
		desc   string
		points int64
		name   string
		class  string
	}{
		{"novato", 0, "Novato", "rank-novato"},
		{"aprendiz", 10, "Aprendiz", "rank-novato"},
		{"colaborador", 100, "Colaborador", "rank-colaborador"},
		{"veterano", 500, "Veterano", "rank-veterano"},
		{"leyenda", 2000, "Leyenda", "rank-leyenda"},
	}
	for _, tc := range cases {
		t.Run(tc.desc, func(t *testing.T) {
			if got := rankName(tc.points); got != tc.name {
				t.Errorf("rankName(%d)=%q, esperaba %q", tc.points, got, tc.name)
			}
			if got := rankClass(tc.points); got != tc.class {
				t.Errorf("rankClass(%d)=%q, esperaba %q", tc.points, got, tc.class)
			}
		})
	}
}

func TestPaginationWindow(t *testing.T) {
	p := pagination(1, 100*int64(feedLimit), feedLimit, "/?tab=recientes")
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

func TestPaginationWindowMiddle(t *testing.T) {
	p := pagination(50, 100*int64(feedLimit), feedLimit, "/?tab=recientes")
	if p.PrevURL == "" || p.NextURL == "" {
		t.Fatal("la página 50 debería tener anterior y siguiente")
	}
	var nums []int
	var gaps, current int
	for _, l := range p.Links {
		if l.Num == 0 {
			gaps++
			continue
		}
		nums = append(nums, l.Num)
		if l.Current {
			current = l.Num
		}
	}
	if gaps != 2 || len(nums) != 7 {
		t.Fatalf("links inesperados: %+v", p.Links)
	}
	want := []int{1, 48, 49, 50, 51, 52, 100}
	for i := range want {
		if nums[i] != want[i] {
			t.Fatalf("números inesperados: %v, esperaba %v", nums, want)
		}
	}
	if current != 50 {
		t.Fatalf("la página actual debería marcarse, current=%d", current)
	}
}

func TestPaginationEdgeCases(t *testing.T) {
	t.Run("sin resultados", func(t *testing.T) {
		p := pagination(1, 0, feedLimit, "/")
		if p.TotalPages != 1 || len(p.Links) != 1 || p.Links[0].Num != 1 || !p.Links[0].Current {
			t.Fatalf("sin resultados: %+v", p)
		}
		if p.PrevURL != "" || p.NextURL != "" {
			t.Fatalf("sin resultados no debería haber prev/next: %+v", p)
		}
	})
	t.Run("borde de página", func(t *testing.T) {
		if got := pagination(1, 20, feedLimit, "/").TotalPages; got != 1 {
			t.Fatalf("20 posts deberían dar 1 página, dio %d", got)
		}
		if got := pagination(1, 21, feedLimit, "/").TotalPages; got != 2 {
			t.Fatalf("21 posts deberían dar 2 páginas, dio %d", got)
		}
	})
	t.Run("base con query", func(t *testing.T) {
		p := pagination(2, 100, feedLimit, "/c/juegos?vista=catalogo")
		if !strings.Contains(p.NextURL, "vista=catalogo&pagina=3") {
			t.Fatalf("la base con query debería usar &: %q", p.NextURL)
		}
	})
	t.Run("página fuera de rango", func(t *testing.T) {
		p := pagination(999, 21, feedLimit, "/")
		if p.NextURL != "" {
			t.Fatalf("una página gigante no debería tener siguiente: %q", p.NextURL)
		}
	})
}

func TestNum(t *testing.T) {
	cases := []struct {
		in   any
		want string
	}{
		{0, "0"},
		{100, "100"},
		{999, "999"},
		{1000, "1.000"},
		{1234567, "1.234.567"},
		{-1, "-1"},
		{-5000, "-5.000"},
		{-1234567, "-1.234.567"},
		{int64(1000000), "1.000.000"},
		{uint(42), "42"},
		{uint64(3000), "3.000"},
		{"no num", "no num"},
	}
	for _, tc := range cases {
		t.Run(fmt.Sprintf("%v", tc.in), func(t *testing.T) {
			if got := num(tc.in); got != tc.want {
				t.Errorf("num(%v)=%q, esperaba %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestRelTime(t *testing.T) {
	now := time.Now()
	cases := []struct {
		desc string
		in   int64
		want string
	}{
		{"ahora", now.Add(-30 * time.Second).Unix(), "ahora"},
		{"un minuto", now.Add(-time.Minute).Unix(), "hace un minuto"},
		{"minutos", now.Add(-5 * time.Minute).Unix(), "hace 5 minutos"},
		{"una hora", now.Add(-time.Hour).Unix(), "hace una hora"},
		{"horas", now.Add(-3 * time.Hour).Unix(), "hace 3 horas"},
		{"un día", now.Add(-24 * time.Hour).Unix(), "hace un día"},
		{"días", now.Add(-2 * 24 * time.Hour).Unix(), "hace 2 días"},
	}
	for _, tc := range cases {
		t.Run(tc.desc, func(t *testing.T) {
			if got := relTime(tc.in); got != tc.want {
				t.Errorf("relTime=%q, esperaba %q", got, tc.want)
			}
		})
	}
	t.Run("fecha absoluta", func(t *testing.T) {
		old := now.Add(-40 * 24 * time.Hour)
		if got := relTime(old.Unix()); !strings.Contains(got, "/") {
			t.Errorf("para fechas viejas debería dar fecha absoluta: %q", got)
		}
	})
}

func TestAbsTime(t *testing.T) {
	unix := time.Now().Unix()
	tm := time.Unix(unix, 0)
	want := tm.Format("02/01/06") + "(" + diasSemana[tm.Weekday()] + ")" + tm.Format("15:04:05")
	if got := absTime(unix); got != want {
		t.Errorf("absTime=%q, esperaba %q", got, want)
	}
}

func TestDateOnly(t *testing.T) {
	unix := time.Now().Unix()
	want := time.Unix(unix, 0).Format("02/01/2006")
	if got := dateOnly(unix); got != want {
		t.Errorf("dateOnly=%q, esperaba %q", got, want)
	}
	if got := dateOnly(unix); strings.Contains(got, ":") {
		t.Errorf("dateOnly no debería incluir hora: %q", got)
	}
}

func TestPlural(t *testing.T) {
	cases := []struct {
		n    any
		want string
	}{
		{0, "puntos"},
		{1, "punto"},
		{2, "puntos"},
		{int64(1), "punto"},
		{uint(1), "punto"},
		{"x", "puntos"},
	}
	for _, tc := range cases {
		if got := plural(tc.n, "punto", "puntos"); got != tc.want {
			t.Errorf("plural(%v)=%q, esperaba %q", tc.n, got, tc.want)
		}
	}
}

func TestPreview(t *testing.T) {
	cases := []struct {
		desc string
		in   string
		n    int
		want string
	}{
		{"corto", "hola", 10, "hola"},
		{"igual", "hola", 4, "hola"},
		{"trunca", "hola mundo", 5, "hola …"},
		{"multibyte", "héllo wörld", 6, "héllo …"},
	}
	for _, tc := range cases {
		t.Run(tc.desc, func(t *testing.T) {
			if got := preview(tc.in, tc.n); got != tc.want {
				t.Errorf("preview(%q, %d)=%q, esperaba %q", tc.in, tc.n, got, tc.want)
			}
		})
	}
}

func TestDict(t *testing.T) {
	m, err := dict("a", 1, "b", "dos")
	if err != nil {
		t.Fatal(err)
	}
	if m["a"] != 1 || m["b"] != "dos" {
		t.Fatalf("dict inesperado: %v", m)
	}

	if _, err := dict("a"); err == nil {
		t.Error("cantidad impar de argumentos debería fallar")
	}
	if _, err := dict(1, 2); err == nil {
		t.Error("una clave no string debería fallar")
	}
}
