package backups

import (
	"archive/zip"
	"compress/flate"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"github.com/MarlonSdS/Yuuko/regras"
)

const nivelCompressaoZIP = flate.BestCompression - 1

// CompactarBackup compacta diretamente as pastas configuradas num ZIP datado.
func CompactarBackup(logger *slog.Logger) (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		err = fmt.Errorf("localizando o diretório do usuário: %w", err)
		logger.Error("Erro ao localizar o diretório do usuário para o backup", "erro", err)
		return "", err
	}
	diretorioBackups, err := regras.PegarCaminhoBackups(logger)
	if err != nil {
		err = fmt.Errorf("localizando o diretório de backups: %w", err)
		logger.Error("Erro ao localizar o destino do backup", "erro", err)
		return "", err
	}
	return compactarPastasDireto(home, diretorioBackups, regras.PegarPastasBackup(), time.Now(), logger)
}

// compactarPastasDireto grava as pastas de origem diretamente no ZIP, sem criar cópia intermediária.
func compactarPastasDireto(home, diretorioBackups string, pastas []string, agora time.Time, logger *slog.Logger) (string, error) {
	if err := os.MkdirAll(diretorioBackups, 0o755); err != nil {
		err = fmt.Errorf("criando diretório de backups %s: %w", diretorioBackups, err)
		logger.Error("Erro ao criar o diretório de backups", "diretorio", diretorioBackups, "erro", err)
		return "", err
	}

	caminhoZIP := filepath.Join(diretorioBackups, "backup-"+agora.Format("02-01-2006")+".zip")
	arquivoZIP, err := os.OpenFile(caminhoZIP, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		err = fmt.Errorf("criando arquivo ZIP %s: %w", caminhoZIP, err)
		logger.Error("Erro ao criar o arquivo ZIP do backup", "arquivo", caminhoZIP, "erro", err)
		return "", err
	}

	compactador := zip.NewWriter(arquivoZIP)
	compactador.RegisterCompressor(zip.Deflate, func(destino io.Writer) (io.WriteCloser, error) {
		return flate.NewWriter(destino, nivelCompressaoZIP)
	})

	for _, pasta := range pastas {
		origem := filepath.Join(home, pasta)
		info, err := os.Lstat(origem)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				logger.Debug("Pasta configurada para backup não encontrada; ignorando", "pasta", origem)
				continue
			}
			err = fmt.Errorf("consultando pasta configurada %s: %w", origem, err)
			logger.Error("Erro ao consultar pasta configurada para backup", "pasta", origem, "erro", err)
			return "", abortarCompactacao(caminhoZIP, arquivoZIP, compactador, err, logger)
		}
		if !info.IsDir() && info.Mode()&os.ModeSymlink == 0 {
			err := fmt.Errorf("origem de backup não é uma pasta ou link simbólico: %s", origem)
			logger.Error("Origem configurada para backup não é uma pasta", "pasta", origem, "erro", err)
			return "", abortarCompactacao(caminhoZIP, arquivoZIP, compactador, err, logger)
		}
		if err := adicionarPastaAoZIP(compactador, origem, pasta, logger); err != nil {
			err = fmt.Errorf("compactando pasta %s: %w", origem, err)
			logger.Error("Erro ao compactar pasta configurada para backup", "pasta", origem, "erro", err)
			return "", abortarCompactacao(caminhoZIP, arquivoZIP, compactador, err, logger)
		}
		logger.Info("Pasta adicionada diretamente ao backup ZIP", "origem", origem, "entrada_zip", pasta)
	}

	if err := compactador.Close(); err != nil {
		err = fmt.Errorf("finalizando arquivo ZIP %s: %w", caminhoZIP, err)
		logger.Error("Erro ao finalizar o arquivo ZIP do backup", "arquivo", caminhoZIP, "erro", err)
		return "", abortarCompactacao(caminhoZIP, arquivoZIP, nil, err, logger)
	}
	if err := arquivoZIP.Sync(); err != nil {
		err = fmt.Errorf("gravando arquivo ZIP %s em disco: %w", caminhoZIP, err)
		logger.Error("Erro ao gravar o arquivo ZIP do backup", "arquivo", caminhoZIP, "erro", err)
		return "", abortarCompactacao(caminhoZIP, arquivoZIP, nil, err, logger)
	}
	if err := arquivoZIP.Close(); err != nil {
		err = fmt.Errorf("fechando arquivo ZIP %s: %w", caminhoZIP, err)
		logger.Error("Erro ao fechar o arquivo ZIP do backup", "arquivo", caminhoZIP, "erro", err)
		return "", removerZIPParcial(caminhoZIP, err, logger)
	}

	logger.Info("Backup ZIP criado diretamente a partir das pastas de origem", "arquivo", caminhoZIP, "nivel_compressao", nivelCompressaoZIP)
	return caminhoZIP, nil
}

// adicionarPastaAoZIP percorre uma pasta original e adiciona seus itens com o nome configurado.
func adicionarPastaAoZIP(compactador *zip.Writer, raiz, nomeRaizZIP string, logger *slog.Logger) error {
	err := filepath.WalkDir(raiz, func(caminho string, entrada os.DirEntry, erroCaminhada error) error {
		if erroCaminhada != nil {
			return fmt.Errorf("percorrendo %s: %w", caminho, erroCaminhada)
		}

		nomeZIP := filepath.ToSlash(nomeRaizZIP)
		if caminho != raiz {
			relativo, err := filepath.Rel(raiz, caminho)
			if err != nil {
				return fmt.Errorf("calculando caminho relativo de %s: %w", caminho, err)
			}
			nomeZIP = filepath.ToSlash(filepath.Join(nomeRaizZIP, relativo))
		}

		info, err := entrada.Info()
		if err != nil {
			return fmt.Errorf("lendo informações de %s: %w", caminho, err)
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return adicionarLinkAoZIP(compactador, caminho, nomeZIP, info, logger)
		}
		if !entrada.IsDir() && !info.Mode().IsRegular() {
			return fmt.Errorf("tipo de arquivo não suportado no backup: %s", caminho)
		}

		cabecalho, err := zip.FileInfoHeader(info)
		if err != nil {
			return fmt.Errorf("criando cabeçalho ZIP para %s: %w", caminho, err)
		}
		cabecalho.Name = nomeZIP
		if entrada.IsDir() {
			cabecalho.Name += "/"
			cabecalho.Method = zip.Store
		} else {
			cabecalho.Method = zip.Deflate
		}
		escritor, err := compactador.CreateHeader(cabecalho)
		if err != nil {
			return fmt.Errorf("criando entrada ZIP para %s: %w", caminho, err)
		}
		if entrada.IsDir() {
			logger.Debug("Pasta adicionada ao arquivo ZIP", "pasta", caminho, "entrada", cabecalho.Name)
			return nil
		}

		arquivo, err := os.Open(caminho)
		if err != nil {
			return fmt.Errorf("abrindo arquivo %s para compactação: %w", caminho, err)
		}
		if _, err := io.Copy(escritor, arquivo); err != nil {
			if errFechamento := arquivo.Close(); errFechamento != nil {
				logger.Error("Erro ao fechar arquivo após falha ao compactar", "arquivo", caminho, "erro", errFechamento)
			}
			return fmt.Errorf("escrevendo arquivo %s no ZIP: %w", caminho, err)
		}
		if err := arquivo.Close(); err != nil {
			return fmt.Errorf("fechando arquivo %s após compactação: %w", caminho, err)
		}
		logger.Debug("Arquivo adicionado ao ZIP", "arquivo", caminho, "entrada", cabecalho.Name)
		return nil
	})
	if err != nil {
		err = fmt.Errorf("adicionando conteúdo de %s ao ZIP: %w", raiz, err)
		logger.Error("Erro ao adicionar conteúdo ao arquivo ZIP", "origem", raiz, "erro", err)
	}
	return err
}

// adicionarLinkAoZIP grava o destino literal de um link como entrada ZIP do tipo link simbólico.
func adicionarLinkAoZIP(compactador *zip.Writer, caminho, nomeZIP string, info os.FileInfo, logger *slog.Logger) error {
	alvo, err := os.Readlink(caminho)
	if err != nil {
		return fmt.Errorf("lendo destino do link simbólico %s: %w", caminho, err)
	}
	cabecalho, err := zip.FileInfoHeader(info)
	if err != nil {
		return fmt.Errorf("criando cabeçalho ZIP para link simbólico %s: %w", caminho, err)
	}
	cabecalho.Name = nomeZIP
	cabecalho.Method = zip.Store
	cabecalho.SetMode(info.Mode())
	escritor, err := compactador.CreateHeader(cabecalho)
	if err != nil {
		return fmt.Errorf("criando entrada ZIP para link simbólico %s: %w", caminho, err)
	}
	if _, err := io.WriteString(escritor, alvo); err != nil {
		return fmt.Errorf("gravando destino do link simbólico %s no ZIP: %w", caminho, err)
	}
	logger.Warn(
		"Link simbólico armazenado no ZIP sem copiar o conteúdo apontado; ele pode ficar quebrado após a restauração",
		"caminho_no_zip", cabecalho.Name, "alvo", alvo,
	)
	return nil
}

// abortarCompactacao fecha recursos abertos e remove o ZIP parcial após uma falha.
func abortarCompactacao(caminhoZIP string, arquivoZIP *os.File, compactador *zip.Writer, erro error, logger *slog.Logger) error {
	if compactador != nil {
		if err := compactador.Close(); err != nil {
			logger.Error("Erro ao fechar o compactador após uma falha", "arquivo", caminhoZIP, "erro", err)
			erro = errors.Join(erro, fmt.Errorf("fechando compactador: %w", err))
		}
	}
	if err := arquivoZIP.Close(); err != nil {
		logger.Error("Erro ao fechar arquivo ZIP incompleto", "arquivo", caminhoZIP, "erro", err)
		erro = errors.Join(erro, fmt.Errorf("fechando arquivo ZIP incompleto: %w", err))
	}
	return removerZIPParcial(caminhoZIP, erro, logger)
}

// removerZIPParcial apaga o arquivo incompleto e registra se a limpeza falhar.
func removerZIPParcial(caminhoZIP string, erro error, logger *slog.Logger) error {
	if err := os.Remove(caminhoZIP); err != nil && !errors.Is(err, os.ErrNotExist) {
		logger.Error("Erro ao remover arquivo ZIP incompleto", "arquivo", caminhoZIP, "erro", err)
		erro = errors.Join(erro, fmt.Errorf("removendo arquivo ZIP incompleto: %w", err))
	}
	return erro
}
