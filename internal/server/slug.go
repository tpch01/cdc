package server

import (
	"errors"
	"strconv"
	"strings"

	"gorm.io/gorm"

	"cdc/internal/models"
)

// maxCommunitySlug es el tamaño del slug en communities.slug.
const maxCommunitySlug = 40

// accentFold mapea vocales acentuadas y letras con diéresis/cedilla a ASCII.
var accentFold = map[rune]rune{
	'á': 'a', 'à': 'a', 'ä': 'a', 'â': 'a', 'ã': 'a',
	'é': 'e', 'è': 'e', 'ë': 'e', 'ê': 'e',
	'í': 'i', 'ì': 'i', 'ï': 'i', 'î': 'i',
	'ó': 'o', 'ò': 'o', 'ö': 'o', 'ô': 'o', 'õ': 'o',
	'ú': 'u', 'ù': 'u', 'ü': 'u', 'û': 'u',
	'ñ': 'n', 'ç': 'c',
}

// slugify arma el slug de una comunidad: minúsculas, sin acentos, solo
// [a-z0-9-], sin guiones duplicados ni en los extremos y de hasta 40 bytes.
func slugify(name string) string {
	var b strings.Builder
	lastDash := false
	for _, r := range strings.ToLower(strings.TrimSpace(name)) {
		if folded, ok := accentFold[r]; ok {
			r = folded
		}
		switch {
		case r >= 'a' && r <= 'z' || r >= '0' && r <= '9':
			b.WriteRune(r)
			lastDash = false
		case b.Len() > 0 && !lastDash:
			b.WriteByte('-')
			lastDash = true
		}
		if b.Len() >= maxCommunitySlug {
			break
		}
	}
	return strings.Trim(b.String(), "-")
}

// uniqueSlug devuelve el primer slug libre a partir de base, agregando un
// sufijo -2, -3… si ya existe. Se llama dentro de la transacción de alta.
func uniqueSlug(tx *gorm.DB, base string) (string, error) {
	candidate := base
	for i := 2; i <= 100; i++ {
		var n int64
		if err := tx.Model(&models.Community{}).Where("slug = ?", candidate).Count(&n).Error; err != nil {
			return "", err
		}
		if n == 0 {
			return candidate, nil
		}
		suffix := "-" + strconv.Itoa(i)
		cut := min(len(base), maxCommunitySlug-len(suffix))
		candidate = strings.TrimRight(base[:cut], "-") + suffix
	}
	return "", errors.New("no se pudo generar un slug libre")
}
