package organizer

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"github.com/MarlonSdS/Yuuko/regras"
)

// Movimento representa a ação planejada para mover um arquivo.
type Movimento struct {
	Nome    string // Nome do arquivo
	Origem  string // Caminho completo do arquivo de origem
	Destino string // Diretório de destino relativo à home
}

func Classificar(dir string, regrasPorExtensao map[string]regras.Regra, logger *slog.Logger) ([]Movimento, error) {
	entradas, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("lendo pasta %s: %w", dir, err)
	}

	var movimentos []Movimento
	for _, e := range entradas {
		if e.IsDir() {
			continue
		}
		ext := strings.ToLower(filepath.Ext(e.Name()))
		regra, ok := regrasPorExtensao[ext]
		if !ok {
			logger.Debug("Arquivo ignorado", "nome", e.Name(), "extensao", ext, "motivo", "extensão não consta nas regras")
			continue
		}
		//logger.Info("Arquivo será movido", "nome", e.Name(), "destino", regra.Destino)
		movimentos = append(movimentos, Movimento{
			Nome:    e.Name(),
			Origem:  filepath.Join(dir, e.Name()),
			Destino: regra.Destino,
		})
	}
	return movimentos, nil
}
