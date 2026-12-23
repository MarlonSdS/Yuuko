package backups

import (
	"fmt"
	"log/slog"
	"os"
	"strings"

	"github.com/MarlonSdS/Yuuko/regras"
)

// EncontrarBackupExistente retorna o nome de um arquivo ZIP de backup existente, se houver.
func EncontrarBackupExistente(logger *slog.Logger) (string, bool, error) {
	diretorio, err := regras.PegarCaminhoBackups(logger)
	if err != nil {
		return "", false, fmt.Errorf("localizando o diretório de backups: %w", err)
	}

	entradas, err := os.ReadDir(diretorio)
	if err != nil {
		if os.IsNotExist(err) {
			logger.Info("Diretório de backups ainda não existe")
			return "", false, nil
		}
		return "", false, fmt.Errorf("lendo diretório de backups %s: %w", diretorio, err)
	}

	for _, entrada := range entradas {
		if entrada.IsDir() {
			continue
		}
		nome := entrada.Name()
		if strings.HasPrefix(nome, "backup-") && strings.HasSuffix(strings.ToLower(nome), ".zip") {
			logger.Info("Backup ZIP anterior encontrado", "arquivo", nome)
			return nome, true, nil
		}
	}

	logger.Info("Nenhum arquivo ZIP de backup encontrado")
	return "", false, nil
}
