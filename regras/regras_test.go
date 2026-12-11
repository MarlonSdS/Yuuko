package regras

import (
	"strings"
	"testing"
)

// TestPegarRegras verifica que as regras formam um mapa válido por extensão.
func TestPegarRegras(t *testing.T) {
	vistas := make(map[string]string)
	for extensao, regra := range PegarRegras() {
		if len(extensao) < 2 || extensao[0] != '.' {
			t.Errorf("regra %s: extensão %q deveria começar com ponto", regra.Nome, extensao)
		}
		if extensao != strings.ToLower(extensao) {
			t.Errorf("regra %s: extensão %q deveria estar em minúsculas", regra.Nome, extensao)
		}
		if outra, ok := vistas[extensao]; ok {
			t.Errorf("extensão %q aparece em %s e em %s", extensao, outra, regra.Nome)
		}
		vistas[extensao] = regra.Nome
	}
	if _, ok := PegarRegras()[".png"]; !ok {
		t.Error("extensão .png deveria estar cadastrada")
	}
}
