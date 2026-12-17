package naming

import (
	"testing"
	"time"
)

func TestNames(t *testing.T) {
	ref := time.Date(2026, 12, 16, 0, 0, 0, 0, time.UTC)
	if got := WithSuffix(Base("aniversario", ref), 1); got != "NewLife_Aniversario_16-12-2026.csv" {
		t.Error(got)
	}
	if got := WithSuffix(Base("ativacao", ref), 3); got != "NewLife_Ativacao_16-12-2026_3.csv" {
		t.Error(got)
	}
	if got := Sanitize("  Promoção de Natal / Bagé.csv"); got != "Promocao_de_Natal_Bage" {
		t.Error(got)
	}
}
