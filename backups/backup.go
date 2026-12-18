// Package backups copia e compacta as pastas configuradas para backup.
package backups

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"github.com/MarlonSdS/Yuuko/regras"
)

// CopiarPastasParaBackup copia as pastas configuradas para uma pasta de preparação datada.
func CopiarPastasParaBackup(logger *slog.Logger) (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		err = fmt.Errorf("localizando o diretório do usuário: %w", err)
		logger.Error("Erro ao localizar o diretório do usuário para copiar os backups", "erro", err)
		return "", err
	}

	diretorioBackups, err := regras.PegarCaminhoBackups(logger)
	if err != nil {
		err = fmt.Errorf("localizando o diretório de backups: %w", err)
		logger.Error("Erro ao localizar o diretório de backups", "erro", err)
		return "", err
	}
	caminho, err := copiarPastasParaDiretório(home, diretorioBackups, regras.PegarPastasBackup(), time.Now(), logger)
	return caminho, err
}

// copiarPastasParaDiretório prepara o diretório datado e copia para ele as pastas existentes.
func copiarPastasParaDiretório(home, diretorioBackups string, pastas []string, agora time.Time, logger *slog.Logger) (string, error) {
	if err := os.MkdirAll(diretorioBackups, 0o755); err != nil {
		logger.Error("Erro ao criar o diretório de backups", "diretorio", diretorioBackups, "erro", err)
		return "", fmt.Errorf("criando diretório de backups %s: %w", diretorioBackups, err)
	}

	destino := filepath.Join(diretorioBackups, "backup-"+agora.Format("02-01-2006"))
	if err := os.Mkdir(destino, 0o755); err != nil {
		logger.Error("Erro ao criar o diretório temporário do backup", "diretorio", destino, "erro", err)
		return "", fmt.Errorf("criando diretório temporário de backup %s: %w", destino, err)
	}

	for _, pasta := range pastas {
		origem := filepath.Join(home, pasta)
		info, err := os.Lstat(origem)
		if err != nil {
			if os.IsNotExist(err) {
				logger.Debug("Pasta configurada para backup não encontrada; ignorando", "pasta", origem)
				continue
			}
			err = fmt.Errorf("consultando pasta %s: %w", origem, err)
			logger.Error("Erro ao consultar pasta configurada para backup", "pasta", origem, "erro", err)
			return limparPreparacao(destino, err, logger)
		}
		if !info.IsDir() && info.Mode()&os.ModeSymlink == 0 {
			err := fmt.Errorf("origem de backup não é uma pasta: %s", origem)
			logger.Error("Origem configurada para backup não é uma pasta", "pasta", origem, "erro", err)
			return limparPreparacao(destino, err, logger)
		}
		caminhoDestino := filepath.Join(destino, pasta)
		if err := copiarDiretorio(origem, caminhoDestino, logger); err != nil {
			err = fmt.Errorf("copiando pasta %s para %s: %w", origem, caminhoDestino, err)
			logger.Error("Erro ao copiar pasta para preparação do backup", "origem", origem, "destino", caminhoDestino, "erro", err)
			return limparPreparacao(destino, err, logger)
		}
		logger.Info("Pasta copiada para preparação de backup", "origem", origem, "destino", filepath.Join(destino, pasta))
	}

	logger.Info("Pastas preparadas para backup", "diretorio", destino)
	return destino, nil
}

// limparPreparacao remove a pasta parcial criada por esta operação e retorna o erro original.
func limparPreparacao(destino string, erro error, logger *slog.Logger) (string, error) {
	if errLimpeza := os.RemoveAll(destino); errLimpeza != nil {
		logger.Error("Erro ao remover a preparação incompleta do backup", "diretorio", destino, "erro", errLimpeza)
		erro = fmt.Errorf("%w; removendo preparação incompleta: %v", erro, errLimpeza)
	}
	return "", erro
}
