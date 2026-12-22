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

// TestCopiarDiretorioPreservaLinkSimbolico verifica que a cópia recria o link sem copiar seu alvo.
func TestCopiarDiretorioPreservaLinkSimbolico(t *testing.T) {
	origem := filepath.Join(t.TempDir(), "Documentos")
	destino := filepath.Join(t.TempDir(), "Documentos")
	if err := os.Mkdir(origem, 0o755); err != nil {
		t.Fatal(err)
	}
	alvo := filepath.Join(t.TempDir(), "arquivo-externo.txt")
	if err := os.WriteFile(alvo, []byte("conteúdo externo"), 0o644); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(origem, "atalho.txt")
	if err := os.Symlink(alvo, link); err != nil {
		t.Fatalf("criando link simbólico de teste: %v", err)
	}

	var saida bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&saida, nil))
	if err := copiarDiretorio(origem, destino, logger); err != nil {
		t.Fatalf("copiarDiretorio retornou erro: %v", err)
	}

	linkCopiado := filepath.Join(destino, "atalho.txt")
	info, err := os.Lstat(linkCopiado)
	if err != nil {
		t.Fatalf("consultando link copiado: %v", err)
	}
	if info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("o destino deveria continuar sendo um link simbólico, modo obtido: %v", info.Mode())
	}
	alvoCopiado, err := os.Readlink(linkCopiado)
	if err != nil {
		t.Fatalf("lendo destino do link copiado: %v", err)
	}
	if alvoCopiado != alvo {
		t.Errorf("destino do link = %q, esperado %q", alvoCopiado, alvo)
	}
	if !strings.Contains(saida.String(), "pode ficar quebrado após a restauração") {
		t.Errorf("o aviso sobre o link não foi registrado: %q", saida.String())
	}
}

// TestCompactarBackupCriaZIP verifica conteúdo, compressão e limpeza da pasta de preparação.
func TestCompactarBackupCriaZIP(t *testing.T) {
	diretorio := filepath.Join(t.TempDir(), "backup-15-12-2026")
	if err := os.MkdirAll(filepath.Join(diretorio, "Imagens", "vazia"), 0o755); err != nil {
		t.Fatal(err)
	}
	conteudo := bytes.Repeat([]byte("conteúdo repetido para verificar a compressão máxima\n"), 2000)
	if err := os.WriteFile(filepath.Join(diretorio, "Imagens", "foto.txt"), conteudo, 0o644); err != nil {
		t.Fatal(err)
	}

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	caminhoZIP, err := CompactarBackup(diretorio, logger)
	if err != nil {
		t.Fatalf("CompactarBackup retornou erro: %v", err)
	}
	if caminhoZIP != diretorio+".zip" {
		t.Fatalf("caminho do ZIP = %q, esperado %q", caminhoZIP, diretorio+".zip")
	}
	if _, err := os.Stat(diretorio); !os.IsNotExist(err) {
		t.Errorf("a pasta de preparação deveria ser removida após compactação; stat retornou %v", err)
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
				t.Errorf("método de compressão = %d, esperado Deflate (%d)", arquivoZIP.Method, zip.Deflate)
			}
			leitor, err := arquivoZIP.Open()
			if err != nil {
				t.Fatalf("abrindo arquivo dentro do ZIP: %v", err)
			}
			conteudoZIP, err := io.ReadAll(leitor)
			if err != nil {
				t.Fatalf("lendo arquivo dentro do ZIP: %v", err)
			}
			if err := leitor.Close(); err != nil {
				t.Fatalf("fechando arquivo dentro do ZIP: %v", err)
			}
			if !bytes.Equal(conteudoZIP, conteudo) {
				t.Error("conteúdo do arquivo no ZIP difere da origem")
			}
			if arquivoZIP.CompressedSize64 >= arquivoZIP.UncompressedSize64 {
				t.Errorf("o conteúdo repetitivo não foi reduzido: comprimido=%d, original=%d", arquivoZIP.CompressedSize64, arquivoZIP.UncompressedSize64)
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

// TestCompactarBackupRegistraErro verifica que falhas ao localizar a preparação aparecem no log.
func TestCompactarBackupRegistraErro(t *testing.T) {
	var saida bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&saida, nil))
	preparacao := filepath.Join(t.TempDir(), "inexistente")

	_, err := CompactarBackup(preparacao, logger)
	if err == nil {
		t.Fatal("esperava erro ao compactar pasta inexistente")
	}
	if !strings.Contains(saida.String(), "Erro ao consultar a pasta preparada para compactação") {
		t.Errorf("o erro não foi registrado no log: %q", saida.String())
	}
}

// TestCompactarBackupPreservaLinkSimbolico verifica metadados e destino do link dentro do ZIP.
func TestCompactarBackupPreservaLinkSimbolico(t *testing.T) {
	diretorio := filepath.Join(t.TempDir(), "backup-15-12-2026")
	if err := os.Mkdir(diretorio, 0o755); err != nil {
		t.Fatal(err)
	}
	alvo := "../fora-do-backup/alvo.txt"
	if err := os.Symlink(alvo, filepath.Join(diretorio, "atalho.txt")); err != nil {
		t.Fatalf("criando link simbólico de teste: %v", err)
	}

	var saida bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&saida, nil))
	caminhoZIP, err := CompactarBackup(diretorio, logger)
	if err != nil {
		t.Fatalf("CompactarBackup retornou erro: %v", err)
	}
	zipLido, err := zip.OpenReader(caminhoZIP)
	if err != nil {
		t.Fatalf("abrindo ZIP criado: %v", err)
	}
	defer zipLido.Close()
	if len(zipLido.File) != 1 {
		t.Fatalf("quantidade de entradas = %d, esperado 1", len(zipLido.File))
	}
	entrada := zipLido.File[0]
	if entrada.Name != "atalho.txt" {
		t.Errorf("nome da entrada = %q, esperado %q", entrada.Name, "atalho.txt")
	}
	if entrada.Mode()&os.ModeSymlink == 0 {
		t.Errorf("a entrada ZIP deveria estar marcada como link simbólico; modo: %v", entrada.Mode())
	}
	leitor, err := entrada.Open()
	if err != nil {
		t.Fatalf("abrindo destino do link no ZIP: %v", err)
	}
	conteudoAlvo, err := io.ReadAll(leitor)
	if err != nil {
		t.Fatalf("lendo destino do link no ZIP: %v", err)
	}
	if err := leitor.Close(); err != nil {
		t.Fatalf("fechando destino do link no ZIP: %v", err)
	}
	if string(conteudoAlvo) != alvo {
		t.Errorf("destino do link no ZIP = %q, esperado %q", conteudoAlvo, alvo)
	}
	if !strings.Contains(saida.String(), "pode ficar quebrado após a restauração") {
		t.Errorf("o aviso sobre o link no ZIP não foi registrado: %q", saida.String())
	}
}

// TestTamanhoPastaContaArquivosELinks verifica a soma dos arquivos sem seguir links simbólicos.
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
		t.Fatalf("criando link simbólico de teste: %v", err)
	}

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	got, err := TamanhoPasta(diretorio, logger)
	if err != nil {
		t.Fatalf("TamanhoPasta retornou erro: %v", err)
	}
	want := int64(len(conteudo) + len(alvo))
	if got != want {
		t.Errorf("tamanho = %d bytes, esperado %d", got, want)
	}
}

// TestTamanhoTotalPastasIgnoraPastasAusentes verifica a soma de diretórios configurados presentes.
func TestTamanhoTotalPastasIgnoraPastasAusentes(t *testing.T) {
	home := t.TempDir()
	conteudoA := []byte("arquivo A")
	conteudoB := []byte("arquivo B com mais dados")
	if err := os.MkdirAll(filepath.Join(home, "Imagens"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(home, "Documentos"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, "Imagens", "a.txt"), conteudoA, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, "Documentos", "b.txt"), conteudoB, 0o644); err != nil {
		t.Fatal(err)
	}

	got, err := tamanhoTotalPastas(home, []string{"Imagens", "Documentos", "Ausente"}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatalf("tamanhoTotalPastas retornou erro: %v", err)
	}
	want := int64(len(conteudoA) + len(conteudoB))
	if got != want {
		t.Errorf("tamanho total = %d bytes, esperado %d", got, want)
	}
}

// TestEspacoLivreConsultaFilesystem verifica a consulta de espaço disponível num diretório temporário.
func TestEspacoLivreConsultaFilesystem(t *testing.T) {
	diretorio := t.TempDir()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	got, err := EspacoLivre(diretorio, logger)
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
