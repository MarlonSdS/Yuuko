package backups

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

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

// BackupPodeSerExecutado informa se a data do backup anterior está há mais de sete dias.
func BackupPodeSerExecutado(nome string, agora time.Time, logger *slog.Logger) (bool, error) {
	const formatoNome = "backup-02-01-2006.zip"
	dataBackup, err := time.Parse(formatoNome, nome)
	if err != nil {
		err = fmt.Errorf("lendo a data do nome do backup %q: %w", nome, err)
		logger.Error("Nome de backup inválido", "arquivo", nome, "erro", err)
		return false, err
	}

	dataAtual := time.Date(agora.Year(), agora.Month(), agora.Day(), 0, 0, 0, 0, time.UTC)
	dataBackup = time.Date(dataBackup.Year(), dataBackup.Month(), dataBackup.Day(), 0, 0, 0, 0, time.UTC)
	diasDesdeBackup := int(dataAtual.Sub(dataBackup).Hours() / 24)
	if diasDesdeBackup <= 7 {
		logger.Info("Backup ignorado; o backup anterior tem sete dias ou menos", "arquivo", nome, "idade_dias", diasDesdeBackup)
		return false, nil
	}

	logger.Info("Backup anterior tem mais de sete dias; novo backup será realizado", "arquivo", nome, "idade_dias", diasDesdeBackup)
	return true, nil
}

// RemoverBackupAnterior apaga o ZIP anterior depois que o novo backup foi criado.
func RemoverBackupAnterior(nomeAnterior, caminhoZIPNovo string, logger *slog.Logger) error {
	if nomeAnterior == "" {
		logger.Debug("Nenhum backup anterior para remover")
		return nil
	}

	diretorio, err := regras.PegarCaminhoBackups(logger)
	if err != nil {
		return fmt.Errorf("localizando o diretório de backups para remover o anterior: %w", err)
	}
	caminhoAnterior := filepath.Join(diretorio, nomeAnterior)
	if filepath.Clean(caminhoAnterior) == filepath.Clean(caminhoZIPNovo) {
		logger.Warn("Backup anterior e novo apontam para o mesmo arquivo; remoção ignorada", "arquivo", caminhoAnterior)
		return nil
	}
	if err := os.Remove(caminhoAnterior); err != nil {
		if os.IsNotExist(err) {
			logger.Info("Backup anterior já não existe; nenhuma remoção necessária", "arquivo", caminhoAnterior)
			return nil
		}
		err = fmt.Errorf("removendo backup anterior %s: %w", caminhoAnterior, err)
		logger.Error("Erro ao remover backup anterior após criar o novo", "arquivo", caminhoAnterior, "backup_novo", caminhoZIPNovo, "erro", err)
		return err
	}

	logger.Info("Backup anterior removido após a criação do novo", "arquivo_anterior", caminhoAnterior, "backup_novo", caminhoZIPNovo)
	return nil
}
