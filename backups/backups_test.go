package backups

import (
	"bytes"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestCopiarPastasParaBackup verifica a cópia recursiva e o caminho datado da preparação.
func TestCopiarPastasParaBackup(t *testing.T) {
	home := t.TempDir()
	destinoBackups := t.TempDir()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	if err := os.MkdirAll(filepath.Join(home, "Imagens", "subpasta"), 0o755); err != nil {
		t.Fatal(err)
	}
	conteudo := []byte("imagem de teste")
	if err := os.WriteFile(filepath.Join(home, "Imagens", "subpasta", "foto.png"), conteudo, 0o640); err != nil {
		t.Fatal(err)
	}

	agora := time.Date(2026, time.December, 15, 10, 30, 0, 0, time.Local)
	got, err := copiarPastasParaDiretório(home, destinoBackups, []string{"Imagens", "Pictures"}, agora, logger)
	if err != nil {
		t.Fatalf("copiarPastasParaDiretório retornou erro: %v", err)
	}
	want := filepath.Join(destinoBackups, "backup-15-12-2026")
	if got != want {
		t.Fatalf("diretório = %q, esperado %q", got, want)
	}

	copiado, err := os.ReadFile(filepath.Join(want, "Imagens", "subpasta", "foto.png"))
	if err != nil {
		t.Fatalf("lendo arquivo copiado: %v", err)
	}
	if string(copiado) != string(conteudo) {
		t.Errorf("conteúdo copiado = %q, esperado %q", copiado, conteudo)
	}
	if _, err := os.Stat(filepath.Join(want, "Pictures")); !os.IsNotExist(err) {
		t.Errorf("pasta ausente deveria ser ignorada; stat retornou %v", err)
	}
}

// TestCopiarPastasParaBackupEvitaSobrescrita verifica que uma preparação da mesma data não é sobrescrita.
func TestCopiarPastasParaBackupEvitaSobrescrita(t *testing.T) {
	destinoBackups := t.TempDir()
	data := time.Date(2026, time.December, 15, 0, 0, 0, 0, time.Local)
	preexistente := filepath.Join(destinoBackups, "backup-15-12-2026")
	if err := os.Mkdir(preexistente, 0o755); err != nil {
		t.Fatal(err)
	}
	_, err := copiarPastasParaDiretório(t.TempDir(), destinoBackups, nil, data, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err == nil {
		t.Fatal("esperava erro ao encontrar preparação existente")
	}
	if info, statErr := os.Stat(preexistente); statErr != nil || !info.IsDir() {
		t.Errorf("a preparação preexistente foi alterada ou removida: info=%v, erro=%v", info, statErr)
	}
}

// TestCopiarArquivoRegistraErro verifica que uma falha ao abrir a origem aparece no log.
func TestCopiarArquivoRegistraErro(t *testing.T) {
	var saida bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&saida, nil))
	origem := filepath.Join(t.TempDir(), "inexistente.txt")
	destino := filepath.Join(t.TempDir(), "copia.txt")

	err := copiarArquivo(origem, destino, 0o644, logger)
	if err == nil {
		t.Fatal("esperava erro ao abrir uma origem inexistente")
	}
	if !strings.Contains(saida.String(), "Erro ao copiar arquivo") {
		t.Errorf("o erro não foi registrado no log: %q", saida.String())
	}
}

// TestCopiarDiretorioRegistraErro verifica que uma falha ao percorrer a origem aparece no log.
func TestCopiarDiretorioRegistraErro(t *testing.T) {
	var saida bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&saida, nil))
	origem := filepath.Join(t.TempDir(), "inexistente")
	destino := filepath.Join(t.TempDir(), "copia")

	err := copiarDiretorio(origem, destino, logger)
	if err == nil {
		t.Fatal("esperava erro ao percorrer uma origem inexistente")
	}
	if !strings.Contains(saida.String(), "Erro durante a cópia recursiva da pasta") {
		t.Errorf("o erro não foi registrado no log: %q", saida.String())
	}
}
