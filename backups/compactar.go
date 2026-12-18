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
)

// CompactarBackup cria um arquivo ZIP com a maior compressão Deflate disponível.
func CompactarBackup(diretorioPreparacao string, logger *slog.Logger) (string, error) {
	info, err := os.Stat(diretorioPreparacao)
	if err != nil {
		err = fmt.Errorf("consultando pasta preparada %s: %w", diretorioPreparacao, err)
		logger.Error("Erro ao consultar a pasta preparada para compactação", "diretorio", diretorioPreparacao, "erro", err)
		return "", err
	}
	if !info.IsDir() {
		err := fmt.Errorf("o caminho preparado para compactação não é uma pasta: %s", diretorioPreparacao)
		logger.Error("Caminho preparado para compactação não é uma pasta", "diretorio", diretorioPreparacao, "erro", err)
		return "", err
	}

	caminhoZIP := diretorioPreparacao + ".zip"
	arquivoZIP, err := os.OpenFile(caminhoZIP, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		err = fmt.Errorf("criando arquivo ZIP %s: %w", caminhoZIP, err)
		logger.Error("Erro ao criar o arquivo ZIP do backup", "arquivo", caminhoZIP, "erro", err)
		return "", err
	}

	compactador := zip.NewWriter(arquivoZIP)
	compactador.RegisterCompressor(zip.Deflate, func(destino io.Writer) (io.WriteCloser, error) {
		return flate.NewWriter(destino, flate.BestCompression)
	})

	if err := adicionarPastaAoZIP(compactador, diretorioPreparacao, logger); err != nil {
		return "", abortarCompactacao(caminhoZIP, arquivoZIP, compactador, err, logger)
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

	logger.Info("Arquivo ZIP criado com compressão máxima", "arquivo", caminhoZIP)
	if err := os.RemoveAll(diretorioPreparacao); err != nil {
		err = fmt.Errorf("removendo pasta temporária %s: %w", diretorioPreparacao, err)
		logger.Error("Erro ao remover a pasta temporária após criar o ZIP", "diretorio", diretorioPreparacao, "erro", err)
		return caminhoZIP, err
	}
	logger.Info("Pasta temporária de backup removida", "diretorio", diretorioPreparacao)
	return caminhoZIP, nil
}

// adicionarPastaAoZIP percorre a pasta preparada e adiciona seus arquivos e diretórios ao ZIP.
func adicionarPastaAoZIP(compactador *zip.Writer, raiz string, logger *slog.Logger) error {
	err := filepath.WalkDir(raiz, func(caminho string, entrada os.DirEntry, erroCaminhada error) error {
		if erroCaminhada != nil {
			return fmt.Errorf("percorrendo %s: %w", caminho, erroCaminhada)
		}
		if caminho == raiz {
			info, err := entrada.Info()
			if err != nil {
				return fmt.Errorf("lendo informações da pasta preparada %s: %w", caminho, err)
			}
			if info.Mode()&os.ModeSymlink == 0 {
				return nil
			}
		}

		nomeZIP := filepath.Base(raiz)
		if caminho != raiz {
			relativo, err := filepath.Rel(raiz, caminho)
			if err != nil {
				return fmt.Errorf("calculando caminho relativo de %s: %w", caminho, err)
			}
			nomeZIP = filepath.ToSlash(relativo)
		}
		info, err := entrada.Info()
		if err != nil {
			return fmt.Errorf("lendo informações de %s: %w", caminho, err)
		}
		if info.Mode()&os.ModeSymlink != 0 {
			alvo, err := os.Readlink(caminho)
			if err != nil {
				return fmt.Errorf("lendo o destino do link simbólico %s: %w", caminho, err)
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
		err = fmt.Errorf("adicionando conteúdo da pasta %s ao ZIP: %w", raiz, err)
		logger.Error("Erro ao adicionar conteúdo ao arquivo ZIP", "diretorio", raiz, "erro", err)
	}
	return err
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
