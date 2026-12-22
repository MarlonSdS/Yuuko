package backups

import (
	"errors"
	"fmt"
	"log/slog"
	"math"
	"os"
	"path/filepath"
	"syscall"

	"github.com/MarlonSdS/Yuuko/regras"
)

const margemLivreBackup uint64 = 5 * 1024 * 1024 * 1024

// TamanhoPasta calcula o total de bytes ocupados pelo conteúdo sem seguir links simbólicos.
func TamanhoPasta(caminho string, logger *slog.Logger) (int64, error) {
	var total int64
	err := filepath.WalkDir(caminho, func(atual string, entrada os.DirEntry, erroCaminhada error) error {
		if erroCaminhada != nil {
			return fmt.Errorf("percorrendo %s: %w", atual, erroCaminhada)
		}

		info, err := entrada.Info()
		if err != nil {
			return fmt.Errorf("lendo informações de %s: %w", atual, err)
		}
		if entrada.IsDir() {
			return nil
		}
		if !info.Mode().IsRegular() && info.Mode()&os.ModeSymlink == 0 {
			return fmt.Errorf("tipo de arquivo não suportado em %s", atual)
		}
		if info.Size() > math.MaxInt64-total {
			return fmt.Errorf("tamanho total excede o limite suportado ao incluir %s", atual)
		}
		total += info.Size()
		return nil
	})
	if err != nil {
		err = fmt.Errorf("calculando tamanho da pasta %s: %w", caminho, err)
		logger.Error("Erro ao calcular o tamanho da pasta", "diretorio", caminho, "erro", err)
		return 0, err
	}
	logger.Info("Tamanho da pasta calculado", "diretorio", caminho, "bytes", total)
	return total, nil
}

// TamanhoTotalPastasBackup soma o tamanho das pastas configuradas para o backup.
func TamanhoTotalPastasBackup(logger *slog.Logger) (int64, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		err = fmt.Errorf("localizando o diretório do usuário: %w", err)
		logger.Error("Erro ao localizar a pasta pessoal para calcular o tamanho do backup", "erro", err)
		return 0, err
	}
	return tamanhoTotalPastas(home, regras.PegarPastasBackup(), logger)
}

// tamanhoTotalPastas soma os tamanhos das pastas existentes numa pasta pessoal informada.
func tamanhoTotalPastas(home string, pastas []string, logger *slog.Logger) (int64, error) {
	var total int64
	for _, pasta := range pastas {
		caminho := filepath.Join(home, pasta)
		if _, err := os.Lstat(caminho); err != nil {
			if errors.Is(err, os.ErrNotExist) {
				logger.Debug("Pasta configurada para backup não encontrada ao calcular tamanho; ignorando", "pasta", caminho)
				continue
			}
			err = fmt.Errorf("consultando pasta %s: %w", caminho, err)
			logger.Error("Erro ao consultar pasta para calcular tamanho do backup", "pasta", caminho, "erro", err)
			return 0, err
		}
		tamanho, err := TamanhoPasta(caminho, logger)
		if err != nil {
			return 0, err
		}
		if tamanho > math.MaxInt64-total {
			err := fmt.Errorf("tamanho total das pastas de backup excede o limite suportado")
			logger.Error("Erro ao somar o tamanho das pastas de backup", "erro", err)
			return 0, err
		}
		total += tamanho
	}
	logger.Info("Tamanho total das pastas de backup calculado", "bytes", total)
	return total, nil
}

// EspacoLivre retorna os bytes disponíveis ao usuário no filesystem do caminho informado.
func EspacoLivre(caminho string, logger *slog.Logger) (uint64, error) {
	caminhoExistente, err := localizarDiretorioExistente(caminho)
	if err != nil {
		err = fmt.Errorf("localizando um diretório existente para consultar o espaço livre em %s: %w", caminho, err)
		logger.Error("Erro ao localizar o filesystem para consultar espaço livre", "caminho", caminho, "erro", err)
		return 0, err
	}

	var estatisticas syscall.Statfs_t
	if err := syscall.Statfs(caminhoExistente, &estatisticas); err != nil {
		err = fmt.Errorf("consultando espaço livre em %s: %w", caminhoExistente, err)
		logger.Error("Erro ao consultar o espaço livre no filesystem", "caminho", caminhoExistente, "erro", err)
		return 0, err
	}
	bytesLivres := estatisticas.Bavail * uint64(estatisticas.Bsize)
	logger.Info("Espaço livre consultado", "caminho", caminhoExistente, "bytes", bytesLivres)
	return bytesLivres, nil
}

// VerificarEspacoParaBackup informa se há espaço para os dados e a margem livre exigida.
func VerificarEspacoParaBackup(logger *slog.Logger) (bool, error) {
	tamanho, err := TamanhoTotalPastasBackup(logger)
	if err != nil {
		return false, err
	}

	diretorioBackups, err := regras.PegarCaminhoBackups(logger)
	if err != nil {
		err = fmt.Errorf("localizando o diretório de backups para verificar espaço: %w", err)
		logger.Error("Erro ao localizar o destino dos backups para verificar espaço", "erro", err)
		return false, err
	}
	livre, err := EspacoLivre(diretorioBackups, logger)
	if err != nil {
		return false, err
	}

	necessario := uint64(tamanho) + margemLivreBackup
	if !temEspacoSuficiente(uint64(tamanho), livre) {
		logger.Warn(
			"Backup cancelado por falta de espaço; a organização dos arquivos continuará normalmente",
			"tamanho_pastas_bytes", tamanho,
			"margem_livre_bytes", margemLivreBackup,
			"espaco_necessario_bytes", necessario,
			"espaco_disponivel_bytes", livre,
		)
		return false, nil
	}

	logger.Info("Espaço disponível suficiente para o backup", "tamanho_pastas_bytes", tamanho, "espaco_disponivel_bytes", livre)
	return true, nil
}

// temEspacoSuficiente compara os bytes livres com os dados e a margem mínima exigida.
func temEspacoSuficiente(tamanhoPastas, espacoLivre uint64) bool {
	return espacoLivre >= tamanhoPastas+margemLivreBackup
}

// localizarDiretorioExistente sobe pela árvore até encontrar um caminho que exista.
func localizarDiretorioExistente(caminho string) (string, error) {
	atual := filepath.Clean(caminho)
	for {
		info, err := os.Stat(atual)
		if err == nil {
			if !info.IsDir() {
				return "", fmt.Errorf("o caminho existente não é um diretório: %s", atual)
			}
			return atual, nil
		}
		if !errors.Is(err, os.ErrNotExist) {
			return "", err
		}
		pai := filepath.Dir(atual)
		if pai == atual {
			return "", err
		}
		atual = pai
	}
}
