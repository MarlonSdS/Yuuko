package logging

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestDefinirPasta verifica os caminhos configurado e padrão para os logs.
func TestDefinirPasta(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	t.Run("usa XDG_STATE_HOME absoluto", func(t *testing.T) {
		stateHome := filepath.Join(t.TempDir(), "estado")
		t.Setenv("XDG_STATE_HOME", stateHome)

		got, err := definirPasta()
		if err != nil {
			t.Fatalf("definirPasta retornou erro: %v", err)
		}
		want := filepath.Join(stateHome, "yuuko", "logs")
		if got != want {
			t.Errorf("pasta = %q, esperado %q", got, want)
		}
	})

	t.Run("usa diretório padrão quando XDG_STATE_HOME não está definido", func(t *testing.T) {
		t.Setenv("XDG_STATE_HOME", "")

		got, err := definirPasta()
		if err != nil {
			t.Fatalf("definirPasta retornou erro: %v", err)
		}
		want := filepath.Join(home, ".local", "state", "yuuko", "logs")
		if got != want {
			t.Errorf("pasta = %q, esperado %q", got, want)
		}
	})

	t.Run("ignora XDG_STATE_HOME relativo", func(t *testing.T) {
		t.Setenv("XDG_STATE_HOME", "estado-relativo")

		got, err := definirPasta()
		if err != nil {
			t.Fatalf("definirPasta retornou erro: %v", err)
		}
		want := filepath.Join(home, ".local", "state", "yuuko", "logs")
		if got != want {
			t.Errorf("pasta = %q, esperado %q", got, want)
		}
	})
}

// TestMontarNomeArquivoLog verifica o formato determinístico do nome do log.
func TestMontarNomeArquivoLog(t *testing.T) {
	instante := time.Date(2025, time.March, 4, 5, 6, 7, 0, time.UTC)
	got := montarNomeArquivoLog(instante)
	want := "yuuko-2025-03-04_05-06-07.log"
	if got != want {
		t.Errorf("nome = %q, esperado %q", got, want)
	}
}

// TestCriarArquivoLog verifica a criação do diretório e do arquivo de log.
func TestCriarArquivoLog(t *testing.T) {
	stateHome := t.TempDir()
	t.Setenv("XDG_STATE_HOME", stateHome)

	arquivo, err := CriarArquivoLog()
	if err != nil {
		t.Fatalf("CriarArquivoLog retornou erro: %v", err)
	}
	t.Cleanup(func() { _ = arquivo.Close() })

	info, err := os.Stat(arquivo.Name())
	if err != nil {
		t.Fatalf("não foi possível localizar o arquivo criado: %v", err)
	}
	if info.IsDir() {
		t.Fatalf("o caminho %q deveria ser um arquivo", arquivo.Name())
	}
	if filepath.Dir(arquivo.Name()) != filepath.Join(stateHome, "yuuko", "logs") {
		t.Errorf("arquivo criado em diretório inesperado: %q", arquivo.Name())
	}
	if !strings.HasPrefix(filepath.Base(arquivo.Name()), "yuuko-") || !strings.HasSuffix(filepath.Base(arquivo.Name()), ".log") {
		t.Errorf("nome de arquivo inesperado: %q", filepath.Base(arquivo.Name()))
	}

	if _, err := io.WriteString(arquivo, "registro de teste\n"); err != nil {
		t.Fatalf("não foi possível escrever no log: %v", err)
	}
	if err := arquivo.Close(); err != nil {
		t.Fatalf("não foi possível fechar o log: %v", err)
	}
	conteudo, err := os.ReadFile(arquivo.Name())
	if err != nil {
		t.Fatalf("não foi possível ler o log: %v", err)
	}
	if string(conteudo) != "registro de teste\n" {
		t.Errorf("conteúdo = %q, esperado %q", conteudo, "registro de teste\n")
	}
}

// TestNovoLogger verifica que o logger envia mensagens ao escritor recebido.
func TestNovoLogger(t *testing.T) {
	var saida bytes.Buffer
	logger := NovoLogger(&saida)
	logger.Info("mensagem de teste", "chave", "valor")
	logger.Debug("detalhe de teste")

	got := saida.String()
	if !strings.Contains(got, "mensagem de teste") || !strings.Contains(got, "chave=valor") {
		t.Errorf("saída do logger não contém a mensagem e o campo esperados: %q", got)
	}
	if !strings.Contains(got, "detalhe de teste") {
		t.Errorf("logger não registrou a mensagem debug: %q", got)
	}
}
