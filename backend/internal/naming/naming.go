// Package naming define o padrão de nomes dos arquivos gerados (AGENTS.md §3.1).
package naming

import (
	"fmt"
	"strings"
	"time"
	"unicode"

	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

var kindLabel = map[string]string{
	"aniversario": "Aniversario",
	"ativacao":    "Ativacao",
	"avulso":      "Editado",
}

// Base devolve "NewLife_<Tipo>_<DD-MM-AAAA>" (sem extensão).
func Base(kind string, ref time.Time) string {
	l, ok := kindLabel[kind]
	if !ok {
		l = "Lista"
	}
	return fmt.Sprintf("NewLife_%s_%s", l, ref.Format("02-01-2006"))
}

// WithSuffix devolve base + "_n" (n>1) + ".csv".
func WithSuffix(base string, n int) string {
	if n <= 1 {
		return base + ".csv"
	}
	return fmt.Sprintf("%s_%d.csv", base, n)
}

// Sanitize limpa um nome digitado pelo usuário: sem acentos, sem espaços, termina em .csv.
func Sanitize(name string) string {
	name = strings.TrimSpace(name)
	name = strings.TrimSuffix(strings.TrimSuffix(name, ".csv"), ".CSV")
	t := transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC)
	name, _, _ = transform.String(t, name)
	var b strings.Builder
	lastUnderscore := false
	for _, c := range name {
		switch {
		case c < 128 && (unicode.IsLetter(c) || unicode.IsDigit(c) || c == '-' || c == '.'):
			b.WriteRune(c)
			lastUnderscore = false
		default:
			if !lastUnderscore && b.Len() > 0 {
				b.WriteRune('_')
				lastUnderscore = true
			}
		}
	}
	out := strings.Trim(b.String(), "_.-")
	if out == "" {
		out = "NewLife_Lista"
	}
	if len(out) > 120 {
		out = out[:120]
	}
	return out
}
