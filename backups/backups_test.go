package backups

import (
	"archive/zip"
	"bytes"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestCompactarPastasDireto verifica que os arquivos entram no ZIP sem cópia intermediária.
func TestCompactarPastasDireto(t *testing.T) {
	home := t.TempDir()
	diretorioBackups := filepath.Join(t.TempDir(), "yuuko", "backups")
	if err := os.MkdirAll(filepath.Join(home, "Imagens", "vazia"), 0o755); err != nil {
		t.Fatal(err)
	}
	conteudo := bytes.Repeat([]byte("conteúdo repetido para testar a compactação\n"), 2000)
	if err := os.WriteFile(filepath.Join(home, "Imagens", "foto.txt"), conteudo, 0o644); err != nil {
		t.Fatal(err)
	}

	data := time.Date(2026, time.December, 22, 10, 30, 0, 0, time.Local)
	caminhoZIP, err := compactarPastasDireto(home, diretorioBackups, []string{"Imagens", "Ausente"}, data, loggerSilencioso())
	if err != nil {
		t.Fatalf("compactarPastasDireto retornou erro: %v", err)
	}
	want := filepath.Join(diretorioBackups, "backup-22-12-2026.zip")
	if caminhoZIP != want {
		t.Fatalf("caminho ZIP = %q, esperado %q", caminhoZIP, want)
	}
	if _, err := os.Stat(filepath.Join(home, "Imagens", "foto.txt")); err != nil {
		t.Errorf("o arquivo original deveria permanecer no lugar: %v", err)
	}
	if _, err := os.Stat(filepath.Join(diretorioBackups, "backup-22-12-2026")); !os.IsNotExist(err) {
		t.Errorf("não deveria existir pasta temporária; stat retornou %v", err)
	}

	zipLido, err := zip.OpenReader(caminhoZIP)
	if err != nil {
		t.Fatalf("abrindo ZIP criado: %v", err)
	}
	defer zipLido.Close()

	var encontrouArquivo, encontrouPastaVazia bool
	for _, arquivoZIP := range zipLido.File {
		switch arquivoZIP.Name {
		case "Imagens/foto.txt":
			encontrouArquivo = true
			if arquivoZIP.Method != zip.Deflate {
				t.Errorf("método ZIP = %d, esperado Deflate", arquivoZIP.Method)
			}
			leitor, err := arquivoZIP.Open()
			if err != nil {
				t.Fatalf("abrindo entrada ZIP: %v", err)
			}
			conteudoZIP, err := io.ReadAll(leitor)
			if err != nil {
				t.Fatalf("lendo entrada ZIP: %v", err)
			}
			if err := leitor.Close(); err != nil {
				t.Fatalf("fechando entrada ZIP: %v", err)
			}
			if !bytes.Equal(conteudoZIP, conteudo) {
				t.Error("conteúdo no ZIP difere do arquivo de origem")
			}
			if arquivoZIP.CompressedSize64 >= arquivoZIP.UncompressedSize64 {
				t.Errorf("conteúdo repetitivo não foi reduzido: comprimido=%d, original=%d", arquivoZIP.CompressedSize64, arquivoZIP.UncompressedSize64)
			}
		case "Imagens/vazia/":
			encontrouPastaVazia = true
		}
	}
	if !encontrouArquivo {
		t.Error("arquivo Imagens/foto.txt não foi incluído no ZIP")
	}
	if !encontrouPastaVazia {
		t.Error("pasta vazia Imagens/vazia não foi incluída no ZIP")
	}
}

// TestCompactarPastasDiretoPreservaLink verifica que o ZIP guarda o link sem copiar seu alvo.
func TestCompactarPastasDiretoPreservaLink(t *testing.T) {
	home := t.TempDir()
	if err := os.MkdirAll(filepath.Join(home, "Documentos"), 0o755); err != nil {
		t.Fatal(err)
	}
	alvo := "../fora-do-backup/alvo.txt"
	if err := os.Symlink(alvo, filepath.Join(home, "Documentos", "atalho.txt")); err != nil {
		t.Fatalf("criando link simbólico: %v", err)
	}
	var saida bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&saida, nil))

	caminhoZIP, err := compactarPastasDireto(home, t.TempDir(), []string{"Documentos"}, time.Date(2026, time.December, 22, 0, 0, 0, 0, time.Local), logger)
	if err != nil {
		t.Fatalf("compactarPastasDireto retornou erro: %v", err)
	}
	zipLido, err := zip.OpenReader(caminhoZIP)
	if err != nil {
		t.Fatalf("abrindo ZIP criado: %v", err)
	}
	defer zipLido.Close()
	if len(zipLido.File) != 2 {
		t.Fatalf("quantidade de entradas = %d, esperado diretório e link", len(zipLido.File))
	}
	var encontrouLink bool
	for _, entrada := range zipLido.File {
		if entrada.Name != "Documentos/atalho.txt" {
			continue
		}
		encontrouLink = true
		if entrada.Mode()&os.ModeSymlink == 0 {
			t.Errorf("entrada ZIP não está marcada como link simbólico: %v", entrada.Mode())
		}
		leitor, err := entrada.Open()
		if err != nil {
			t.Fatalf("abrindo link no ZIP: %v", err)
		}
		conteudo, err := io.ReadAll(leitor)
		if err != nil {
			t.Fatalf("lendo destino do link no ZIP: %v", err)
		}
		if err := leitor.Close(); err != nil {
			t.Fatalf("fechando link no ZIP: %v", err)
		}
		if string(conteudo) != alvo {
			t.Errorf("destino armazenado = %q, esperado %q", conteudo, alvo)
		}
	}
	if !encontrouLink {
		t.Error("link simbólico não foi incluído no ZIP")
	}
	if !strings.Contains(saida.String(), "pode ficar quebrado após a restauração") {
		t.Errorf("aviso sobre o link não foi registrado: %q", saida.String())
	}
}

// TestCompactarPastasDiretoFalhaSemSobrescrever verifica que um ZIP existente é preservado.
func TestCompactarPastasDiretoFalhaSemSobrescrever(t *testing.T) {
	home := t.TempDir()
	diretorioBackups := t.TempDir()
	data := time.Date(2026, time.December, 22, 0, 0, 0, 0, time.Local)
	preexistente := filepath.Join(diretorioBackups, "backup-22-12-2026.zip")
	conteudoOriginal := []byte("backup anterior")
	if err := os.WriteFile(preexistente, conteudoOriginal, 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := compactarPastasDireto(home, diretorioBackups, nil, data, loggerSilencioso())
	if err == nil {
		t.Fatal("esperava erro ao tentar sobrescrever um ZIP existente")
	}
	conteudoAtual, err := os.ReadFile(preexistente)
	if err != nil {
		t.Fatalf("lendo ZIP preexistente: %v", err)
	}
	if !bytes.Equal(conteudoAtual, conteudoOriginal) {
		t.Error("o ZIP preexistente foi alterado")
	}
}

// TestTamanhoPastaContaArquivosELinks verifica que links contam pelo próprio tamanho e não pelo alvo.
func TestTamanhoPastaContaArquivosELinks(t *testing.T) {
	diretorio := t.TempDir()
	conteudo := []byte("conteúdo local")
	if err := os.WriteFile(filepath.Join(diretorio, "local.txt"), conteudo, 0o644); err != nil {
		t.Fatal(err)
	}
	alvo := filepath.Join(t.TempDir(), "destino-externo.txt")
	if err := os.WriteFile(alvo, []byte("não deve ser contado"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(alvo, filepath.Join(diretorio, "atalho")); err != nil {
		t.Fatalf("criando link simbólico: %v", err)
	}
	got, err := TamanhoPasta(diretorio, loggerSilencioso())
	if err != nil {
		t.Fatalf("TamanhoPasta retornou erro: %v", err)
	}
	if want := int64(len(conteudo) + len(alvo)); got != want {
		t.Errorf("tamanho = %d bytes, esperado %d", got, want)
	}
}

// TestTamanhoTotalPastasIgnoraPastasAusentes verifica a soma dos diretórios configurados presentes.
func TestTamanhoTotalPastasIgnoraPastasAusentes(t *testing.T) {
	home := t.TempDir()
	conteudoA := []byte("arquivo A")
	conteudoB := []byte("arquivo B com mais dados")
	for pasta, conteudo := range map[string][]byte{"Imagens": conteudoA, "Documentos": conteudoB} {
		if err := os.MkdirAll(filepath.Join(home, pasta), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(home, pasta, "arquivo.txt"), conteudo, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got, err := tamanhoTotalPastas(home, []string{"Imagens", "Documentos", "Ausente"}, loggerSilencioso())
	if err != nil {
		t.Fatalf("tamanhoTotalPastas retornou erro: %v", err)
	}
	if want := int64(len(conteudoA) + len(conteudoB)); got != want {
		t.Errorf("tamanho total = %d bytes, esperado %d", got, want)
	}
}

// TestEspacoLivreConsultaFilesystem verifica a consulta de espaço disponível num diretório temporário.
func TestEspacoLivreConsultaFilesystem(t *testing.T) {
	got, err := EspacoLivre(t.TempDir(), loggerSilencioso())
	if err != nil {
		t.Fatalf("EspacoLivre retornou erro: %v", err)
	}
	if got == 0 {
		t.Error("a consulta retornou zero bytes livres")
	}
}

// TestTemEspacoSuficiente verifica a margem de cinco GiB nos limites da comparação.
func TestTemEspacoSuficiente(t *testing.T) {
	tamanhoPastas := uint64(3 * 1024 * 1024 * 1024)
	necessario := tamanhoPastas + margemLivreBackup
	if temEspacoSuficiente(tamanhoPastas, necessario-1) {
		t.Error("deveria cancelar quando falta um byte para atingir a margem")
	}
	if !temEspacoSuficiente(tamanhoPastas, necessario) {
		t.Error("deveria permitir quando há exatamente os dados mais cinco GiB livres")
	}
}

// TestEncontrarBackupExistente trata a ausência do diretório como ausência normal de backup.
func TestEncontrarBackupExistenteSemDiretorio(t *testing.T) {
	stateHome := t.TempDir()
	t.Setenv("XDG_STATE_HOME", stateHome)

	nome, encontrado, err := EncontrarBackupExistente(loggerSilencioso())
	if err != nil {
		t.Fatalf("EncontrarBackupExistente retornou erro: %v", err)
	}
	if encontrado || nome != "" {
		t.Errorf("resultado = (%q, %v), esperado backup ausente", nome, encontrado)
	}
}

// TestEncontrarBackupExistenteDiretorioVazio trata um diretório de backups sem ZIP como ausência normal.
func TestEncontrarBackupExistenteDiretorioVazio(t *testing.T) {
	stateHome := t.TempDir()
	diretorio := filepath.Join(stateHome, "yuuko", "backups")
	if err := os.MkdirAll(diretorio, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("XDG_STATE_HOME", stateHome)

	nome, encontrado, err := EncontrarBackupExistente(loggerSilencioso())
	if err != nil {
		t.Fatalf("EncontrarBackupExistente retornou erro: %v", err)
	}
	if encontrado || nome != "" {
		t.Errorf("resultado = (%q, %v), esperado backup ausente", nome, encontrado)
	}
}

// TestEncontrarBackupExistenteIgnoraOutrosArquivos retorna somente ZIPs com prefixo de backup.
func TestEncontrarBackupExistenteIgnoraOutrosArquivos(t *testing.T) {
	stateHome := t.TempDir()
	diretorio := filepath.Join(stateHome, "yuuko", "backups")
	if err := os.MkdirAll(filepath.Join(diretorio, "backup-pasta.zip"), 0o755); err != nil {
		t.Fatal(err)
	}
	for nome, conteudo := range map[string]string{
		"anotacoes.zip":         "ignorar",
		"backup-antigo.txt":     "ignorar",
		"backup-22-12-2026.zip": "backup",
	} {
		if err := os.WriteFile(filepath.Join(diretorio, nome), []byte(conteudo), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("XDG_STATE_HOME", stateHome)

	nome, encontrado, err := EncontrarBackupExistente(loggerSilencioso())
	if err != nil {
		t.Fatalf("EncontrarBackupExistente retornou erro: %v", err)
	}
	if !encontrado || nome != "backup-22-12-2026.zip" {
		t.Errorf("resultado = (%q, %v), esperado ZIP de backup", nome, encontrado)
	}
}

// TestBackupPodeSerExecutadoAvaliaSeteDias testa o limite de sete dias e datas futuras.
func TestBackupPodeSerExecutadoAvaliaSeteDias(t *testing.T) {
	agora := time.Date(2026, time.December, 25, 16, 0, 0, 0, time.Local)
	testes := []struct {
		nome string
		quer bool
	}{
		{nome: "backup-18-12-2026.zip", quer: false}, // exatamente sete dias
		{nome: "backup-17-12-2026.zip", quer: true},  // oito dias
		{nome: "backup-26-12-2026.zip", quer: false}, // data futura
	}
	for _, teste := range testes {
		t.Run(teste.nome, func(t *testing.T) {
			got, err := BackupPodeSerExecutado(teste.nome, agora, loggerSilencioso())
			if err != nil {
				t.Fatalf("BackupPodeSerExecutado retornou erro: %v", err)
			}
			if got != teste.quer {
				t.Errorf("resultado = %v, esperado %v", got, teste.quer)
			}
		})
	}
}

// TestBackupPodeSerExecutadoRejeitaNomeInvalido verifica que a data precisa seguir o padrão do ZIP.
func TestBackupPodeSerExecutadoRejeitaNomeInvalido(t *testing.T) {
	_, err := BackupPodeSerExecutado("backup-data-invalida.zip", time.Now(), loggerSilencioso())
	if err == nil {
		t.Fatal("esperava erro para nome de backup sem data válida")
	}
}

// TestRemoverBackupAnteriorApagaSomenteOAnterior verifica a limpeza após criar o novo ZIP.
func TestRemoverBackupAnteriorApagaSomenteOAnterior(t *testing.T) {
	stateHome := t.TempDir()
	diretorio := filepath.Join(stateHome, "yuuko", "backups")
	if err := os.MkdirAll(diretorio, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("XDG_STATE_HOME", stateHome)
	antigo := filepath.Join(diretorio, "backup-01-12-2026.zip")
	novo := filepath.Join(diretorio, "backup-25-12-2026.zip")
	if err := os.WriteFile(antigo, []byte("antigo"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(novo, []byte("novo"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := RemoverBackupAnterior(filepath.Base(antigo), novo, loggerSilencioso()); err != nil {
		t.Fatalf("RemoverBackupAnterior retornou erro: %v", err)
	}
	if _, err := os.Stat(antigo); !os.IsNotExist(err) {
		t.Errorf("backup anterior deveria ter sido removido; stat retornou %v", err)
	}
	conteudo, err := os.ReadFile(novo)
	if err != nil {
		t.Fatalf("backup novo deveria permanecer: %v", err)
	}
	if string(conteudo) != "novo" {
		t.Errorf("conteúdo do backup novo = %q, esperado %q", conteudo, "novo")
	}
}

// TestRemoverBackupAnteriorSemAnterior verifica que uma primeira execução não exige limpeza.
func TestRemoverBackupAnteriorSemAnterior(t *testing.T) {
	if err := RemoverBackupAnterior("", "", loggerSilencioso()); err != nil {
		t.Fatalf("RemoverBackupAnterior sem backup anterior retornou erro: %v", err)
	}
}

// loggerSilencioso cria logger de teste sem saída.
func loggerSilencioso() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}
