package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/MarlonSdS/Yuuko/backups"
	"github.com/MarlonSdS/Yuuko/logging"
	"github.com/MarlonSdS/Yuuko/organizer"
	"github.com/MarlonSdS/Yuuko/regras"
)

func contarPorExtensao(dir string) (map[string]int, error) {
	entradas, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("lendo pasta %s: %w", dir, err)
	}

	contagem := make(map[string]int)
	for _, e := range entradas {
		if e.IsDir() {
			continue
		}
		ext := strings.ToLower(filepath.Ext(e.Name()))
		contagem[ext]++
	}
	return contagem, nil
}

func main() {
	err := run()
	if err != nil {
		fmt.Fprintln(os.Stderr, "Erro:", err)
		os.Exit(1)
	}
}

func run() error {
	arquivo, err := logging.CriarArquivoLog()
	if err != nil {
		return fmt.Errorf("criando arquivo de logs: %w", err)
	}
	fmt.Println("Guardando logs em:", arquivo.Name())
	defer arquivo.Close()

	logger := logging.NovoLogger(io.MultiWriter(os.Stdout, arquivo))

	home, err := os.UserHomeDir()
	if err != nil {
		logger.Error("Erro ao localizar a Home", "erro", err)
		return fmt.Errorf("localizando a Home: %w", err)
	}

	downloads := filepath.Join(home, "Downloads")
	logger.Info("Iniciando a classificação de arquivos", "diretorio", downloads)

	c, err := contarPorExtensao(downloads)
	if err != nil {
		logger.Error("Erro ao contar arquivos", "erro", err)
		return fmt.Errorf("contando arquivos por extensão: %w", err)
	}
	logger.Info("Contagem de arquivos por extensão", "contagem", c)

	regrasPorExtensao := regras.PegarRegras()
	movimentos, err := organizer.Classificar(downloads, regrasPorExtensao, logger)
	if err != nil {
		logger.Error("Erro ao classificar arquivos", "erro", err)
		return fmt.Errorf("classificando arquivos: %w", err)
	}
	logger.Info("Arquivos classificados com sucesso", "quantidade", len(movimentos))

	err = organizer.MoverArquivos(movimentos, logger)
	if err != nil {
		logger.Error("Erro ao mover arquivos", "erro", err)
		return fmt.Errorf("movendo arquivos: %w", err)
	}

	espacoSuficiente, err := backups.VerificarEspacoParaBackup(logger)
	if err != nil {
		logger.Error("Erro ao verificar o espaço disponível para backup", "erro", err)
		return fmt.Errorf("verificando espaço para backup: %w", err)
	}
	if !espacoSuficiente {
		fmt.Println("Backup cancelado por falta de espaço livre. A organização dos arquivos foi concluída.")
		return nil
	}

	diretorioPreparacao, err := backups.CopiarPastasParaBackup(logger)
	if err != nil {
		logger.Error("Erro ao copiar pastas para backup", "erro", err)
		return fmt.Errorf("copiando pastas para backup: %w", err)
	}
	logger.Info("Pastas copiadas para preparação do backup", "diretorio", diretorioPreparacao)

	caminhoZIP, err := backups.CompactarBackup(diretorioPreparacao, logger)
	if err != nil {
		logger.Error("Erro ao compactar o backup", "diretorio", diretorioPreparacao, "erro", err)
		return fmt.Errorf("compactando backup: %w", err)
	}
	logger.Info("Backup concluído", "arquivo", caminhoZIP)

	fmt.Println("Organização e backup concluídos com sucesso!")
	return nil
}
