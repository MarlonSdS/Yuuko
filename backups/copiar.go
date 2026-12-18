package backups

import (
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
)

// copiarDiretorio copia recursivamente uma pasta, preservando permissões e subpastas.
func copiarDiretorio(origem, destino string, logger *slog.Logger) (erroFinal error) {
	defer func() {
		if erroFinal != nil {
			logger.Error("Erro durante a cópia recursiva da pasta", "origem", origem, "destino", destino, "erro", erroFinal)
		}
	}()

	return filepath.WalkDir(origem, func(caminho string, entrada fs.DirEntry, erroCaminhada error) error {
		if erroCaminhada != nil {
			return erroCaminhada
		}
		relativo, err := filepath.Rel(origem, caminho)
		if err != nil {
			return fmt.Errorf("calculando caminho relativo de %s: %w", caminho, err)
		}
		caminhoDestino := filepath.Join(destino, relativo)

		info, err := entrada.Info()
		if err != nil {
			return fmt.Errorf("lendo informações de %s: %w", caminho, err)
		}
		if info.Mode()&os.ModeSymlink != 0 {
			if err := copiarLinkSimbolico(caminho, caminhoDestino, logger); err != nil {
				return err
			}
			return nil
		}
		if entrada.IsDir() {
			if err := os.MkdirAll(caminhoDestino, info.Mode().Perm()); err != nil {
				return fmt.Errorf("criando pasta %s: %w", caminhoDestino, err)
			}
			return nil
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("tipo de arquivo não suportado em %s", caminho)
		}
		if err := copiarArquivo(caminho, caminhoDestino, info.Mode().Perm(), logger); err != nil {
			return err
		}
		return nil
	})
}

// copiarLinkSimbolico recria o link sem percorrer ou copiar o caminho apontado.
func copiarLinkSimbolico(origem, destino string, logger *slog.Logger) error {
	alvo, err := os.Readlink(origem)
	if err != nil {
		err = fmt.Errorf("lendo o destino do link simbólico %s: %w", origem, err)
		logger.Error("Erro ao ler link simbólico durante a cópia do backup", "origem", origem, "erro", err)
		return err
	}
	if err := os.Symlink(alvo, destino); err != nil {
		err = fmt.Errorf("recriando link simbólico %s em %s: %w", origem, destino, err)
		logger.Error("Erro ao recriar link simbólico na preparação do backup", "origem", origem, "destino", destino, "erro", err)
		return err
	}
	logger.Warn(
		"Link simbólico incluído no backup sem copiar o conteúdo apontado; ele pode ficar quebrado após a restauração",
		"origem", origem, "destino_no_backup", destino, "alvo", alvo,
	)
	return nil
}

// copiarArquivo copia um arquivo regular e aplica as permissões originais no destino.
func copiarArquivo(origem, destino string, permissoes fs.FileMode, logger *slog.Logger) (erroFinal error) {
	defer func() {
		if erroFinal != nil {
			logger.Error("Erro ao copiar arquivo", "origem", origem, "destino", destino, "erro", erroFinal)
		}
	}()

	entrada, err := os.Open(origem)
	if err != nil {
		return fmt.Errorf("abrindo arquivo %s: %w", origem, err)
	}
	defer func() {
		if err := entrada.Close(); err != nil {
			logger.Error("Erro ao fechar arquivo de origem após a cópia", "arquivo", origem, "erro", err)
			if erroFinal == nil {
				erroFinal = fmt.Errorf("fechando arquivo de origem %s: %w", origem, err)
			}
		}
	}()

	saida, err := os.OpenFile(destino, os.O_CREATE|os.O_EXCL|os.O_WRONLY, permissoes)
	if err != nil {
		return fmt.Errorf("criando arquivo %s: %w", destino, err)
	}
	if _, err := io.Copy(saida, entrada); err != nil {
		if errFechamento := saida.Close(); errFechamento != nil {
			logger.Error("Erro ao fechar arquivo de destino após falha na cópia", "arquivo", destino, "erro", errFechamento)
		}
		return fmt.Errorf("copiando arquivo %s: %w", origem, err)
	}
	if err := saida.Close(); err != nil {
		return fmt.Errorf("fechando arquivo %s: %w", destino, err)
	}
	if err := os.Chmod(destino, permissoes); err != nil {
		return fmt.Errorf("aplicando permissões em %s: %w", destino, err)
	}
	return nil
}
