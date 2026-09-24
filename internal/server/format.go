package server

import (
	"errors"
	"fmt"
	"html/template"
	"regexp"
	"strconv"
	"strings"
	"time"
)

func rankName(points int64) string {
	switch {
	case points >= 2000:
		return "Leyenda"
	case points >= 500:
		return "Veterano"
	case points >= 100:
		return "Colaborador"
	case points >= 10:
		return "Aprendiz"
	default:
		return "Novato"
	}
}

func rankClass(points int64) string {
	switch {
	case points >= 2000:
		return "rank-leyenda"
	case points >= 500:
		return "rank-veterano"
	case points >= 100:
		return "rank-colaborador"
	default:
		return "rank-novato"
	}
}

var diasSemana = [...]string{"dom", "lun", "mar", "mié", "jue", "vie", "sáb"}

func absTime(unix int64) string {
	t := time.Unix(unix, 0)
	return t.Format("02/01/06") + "(" + diasSemana[t.Weekday()] + ")" + t.Format("15:04:05")
}

// dateOnly es la fecha sin hora ni día de la semana: para "en cdc desde".
func dateOnly(unix int64) string {
	return time.Unix(unix, 0).Format("02/01/2006")
}

var quoteRe = regexp.MustCompile(`&gt;&gt;(\d+)`)

// formatBody escapa el contenido y recién después decora greentext y quotelinks.
func formatBody(s string) template.HTML { return formatBodyIn(0, s) }

// formatBodyIn es formatBody con los quotelinks apuntando a
// /posts/{postID}#cN: en vistas donde el post no está completo (perfil) el
// ancla local no existe.
func formatBodyIn(postID uint, s string) template.HTML {
	href := "#c$1"
	if postID != 0 {
		href = "/posts/" + strconv.FormatUint(uint64(postID), 10) + "#c$1"
	}
	link := `<a class="quote-link" href="` + href + `">&gt;&gt;$1</a>`
	var b strings.Builder
	for i, line := range strings.Split(s, "\n") {
		if i > 0 {
			b.WriteByte('\n')
		}
		esc := template.HTMLEscapeString(line)
		esc = quoteRe.ReplaceAllString(esc, link)
		if strings.HasPrefix(line, ">") && !strings.HasPrefix(line, ">>") {
			b.WriteString(`<span class="greentext">` + esc + `</span>`)
		} else {
			b.WriteString(esc)
		}
	}
	return template.HTML(b.String())
}

func relTime(unix int64) string {
	d := time.Since(time.Unix(unix, 0))
	switch {
	case d < time.Minute:
		return "ahora"
	case d < 2*time.Minute:
		return "hace un minuto"
	case d < time.Hour:
		return fmt.Sprintf("hace %d minutos", int(d.Minutes()))
	case d < 2*time.Hour:
		return "hace una hora"
	case d < 24*time.Hour:
		return fmt.Sprintf("hace %d horas", int(d.Hours()))
	case d < 48*time.Hour:
		return "hace un día"
	case d < 30*24*time.Hour:
		return fmt.Sprintf("hace %d días", int(d.Hours()/24))
	default:
		return time.Unix(unix, 0).Format("02/01/2006")
	}
}

func num(v any) string {
	n, ok := asInt(v)
	if !ok {
		return fmt.Sprintf("%v", v)
	}
	s := strconv.FormatInt(n, 10)
	if len(s) <= 3 { // caso común: sin separadores
		return s
	}
	neg := strings.HasPrefix(s, "-")
	if neg {
		s = s[1:]
	}
	var b strings.Builder
	b.Grow(len(s) + len(s)/3 + 1)
	if neg {
		b.WriteByte('-')
	}
	for i := 0; i < len(s); i++ {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

// plural devuelve la forma singular si la cantidad es 1 y la plural en
// cualquier otro caso: "1 punto" / "2 puntos". Acepta los mismos tipos que num.
func plural(n any, singular, pluralForm string) string {
	if v, ok := asInt(n); ok && v == 1 {
		return singular
	}
	return pluralForm
}

// asInt normaliza los tipos numéricos que llegan desde las vistas.
func asInt(v any) (int64, bool) {
	switch x := v.(type) {
	case int:
		return int64(x), true
	case int64:
		return x, true
	case uint:
		return int64(x), true
	case uint64:
		return int64(x), true
	}
	return 0, false
}

func preview(s string, n int) string {
	if len(s) <= n {
		return s
	}
	runes := []rune(s)
	if len(runes) <= n {
		return s
	}
	return string(runes[:n]) + "…"
}

// onoff traduce un booleano de preferencia al valor si/no que va en los
// atributos data-* de <html> (los lee el CSS).
func onoff(v bool) string {
	if v {
		return prefSi
	}
	return prefNo
}

func dict(values ...any) (map[string]any, error) {
	if len(values)%2 != 0 {
		return nil, errors.New("dict: cantidad impar de argumentos")
	}
	m := make(map[string]any, len(values)/2)
	for i := 0; i < len(values); i += 2 {
		key, ok := values[i].(string)
		if !ok {
			return nil, errors.New("dict: claves deben ser strings")
		}
		m[key] = values[i+1]
	}
	return m, nil
}
