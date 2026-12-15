package regras

import (
	"bytes"
	"log/slog"
	"path/filepath"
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

// TestPegarPastasBackup verifica a lista de pastas e protege a configuração contra alterações externas.
func TestPegarPastasBackup(t *testing.T) {
	got := PegarPastasBackup()
	if len(got) == 0 {
		t.Fatal("a lista de pastas para backup não deveria estar vazia")
	}
	if got[0] != "Imagens" {
		t.Errorf("primeira pasta = %q, esperado %q", got[0], "Imagens")
	}
	got[0] = "alterada"
	if PegarPastasBackup()[0] != "Imagens" {
		t.Error("alterar a lista retornada modificou a configuração interna")
	}
}

// TestPegarCaminhoBackups verifica o caminho padrão e o uso de XDG_STATE_HOME.
func TestPegarCaminhoBackups(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	logger := slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil))

	t.Run("usa XDG_STATE_HOME absoluto", func(t *testing.T) {
		stateHome := filepath.Join(t.TempDir(), "estado")
		t.Setenv("XDG_STATE_HOME", stateHome)

		got, err := PegarCaminhoBackups(logger)
		if err != nil {
			t.Fatalf("PegarCaminhoBackups retornou erro: %v", err)
		}
		want := filepath.Join(stateHome, "yuuko", "backups")
		if got != want {
			t.Errorf("caminho = %q, esperado %q", got, want)
		}
	})

	t.Run("usa diretório padrão quando XDG_STATE_HOME não é absoluto", func(t *testing.T) {
		for _, valor := range []string{"", "estado-relativo"} {
			t.Setenv("XDG_STATE_HOME", valor)
			got, err := PegarCaminhoBackups(logger)
			if err != nil {
				t.Fatalf("PegarCaminhoBackups retornou erro: %v", err)
			}
			want := filepath.Join(home, ".local", "state", "yuuko", "backups")
			if got != want {
				t.Errorf("XDG_STATE_HOME=%q: caminho = %q, esperado %q", valor, got, want)
			}
		}
	})

	t.Run("registra erro ao localizar diretório do usuário", func(t *testing.T) {
		t.Setenv("XDG_STATE_HOME", "")
		t.Setenv("HOME", "")
		var saida bytes.Buffer
		logger := slog.New(slog.NewTextHandler(&saida, nil))

		_, err := PegarCaminhoBackups(logger)
		if err == nil {
			t.Fatal("esperava erro ao localizar o diretório do usuário")
		}
		if !strings.Contains(saida.String(), "Erro ao localizar o diretório do usuário para os backups") {
			t.Errorf("o logger não registrou o erro: %q", saida.String())
		}
	})
}
