# Yuuko

Yuuko é um organizador de arquivos escrito em Go. Ele analisa os arquivos de uma pasta de origem, identifica aqueles cuja extensão está cadastrada em uma regra e os move para diretórios organizados dentro da pasta pessoal do usuário. Arquivos sem regra correspondente são mantidos na origem.

Atualmente, a execução usa `~/Downloads` como origem. A pasta é examinada apenas no primeiro nível: subpastas não são percorridas. A origem e as regras estão definidas diretamente no código e poderão ser configuráveis em uma etapa futura.

## Requisitos

- Go 1.26.4 ou compatível com a versão declarada em `go.mod`.

O projeto não declara dependências externas: utiliza a biblioteca padrão do Go.

## Executar

Na raiz do repositório, execute:

```sh
go run .
```

O programa cria o arquivo de log, identifica a pasta `Downloads` do usuário atual, classifica os arquivos conhecidos, move-os para os destinos correspondentes e cria um backup ZIP das pastas configuradas. O backup é gerado a cada execução. Para gerar um executável:

```sh
go build -o yuuko .
```

Para executar e ver as mensagens do programa, abra um terminal na pasta onde o executável foi gerado e rode `./yuuko`. Não abra o executável com duplo clique: assim, o terminal não será aberto para exibir as mensagens.

Arquivos com extensão não cadastrada, sem extensão ou que sejam diretórios são ignorados. Ao encontrar um erro durante a classificação, movimentação ou backup, o programa registra a falha e encerra com código diferente de zero.

## Fluxo da aplicação

O ponto de entrada é `main.go`. A função `main` chama `run`, apresenta no terminal qualquer erro final e encerra com código de erro quando necessário. `run` coordena as etapas:

1. Cria o arquivo de log e configura um logger que escreve tanto no terminal quanto no arquivo.
2. Obtém a pasta pessoal do usuário e monta o caminho `Downloads` dentro dela.
3. Conta os arquivos por extensão para registrar um resumo inicial.
4. Obtém as regras de extensão e pede ao módulo `organizer` que classifique os arquivos.
5. Move os arquivos classificados e registra o resultado.
6. Copia as pastas configuradas para uma preparação datada, cria um ZIP com compressão Deflate máxima e remove a preparação após concluir o arquivo.

## Módulo `organizer`

O pacote `organizer` concentra as regras de classificação, a criação da lista de movimentos e a movimentação dos arquivos. Seus arquivos ficam no diretório `organizer/`.

### Tipos

- `Regra` representa uma categoria. Possui um nome, uma lista de extensões e o caminho de destino relativo à pasta pessoal.
- `Movimento` representa uma ação planejada: guarda o nome do arquivo, seu caminho completo de origem e o destino relativo à pasta pessoal.

### Funções

- `PegarRegras() map[string]Regra`, em `organizer/regras.go`: transforma a tabela de regras em um mapa indexado pela extensão. As extensões são escritas em minúsculas e incluem o ponto inicial. É aqui que se cadastram ou alteram as extensões, categorias e pastas de destino.
- `Classificar(dir, regras, logger) ([]Movimento, error)`, em `organizer/classificar.go`: lê as entradas diretamente dentro de `dir`, ignora diretórios, obtém a extensão do nome do arquivo e a converte para minúsculas. Se houver regra, adiciona um `Movimento` à lista. Se não houver, registra a razão em nível `Debug` e deixa o arquivo onde está. Erros ao ler a pasta são retornados ao chamador.
- `MoverArquivos(movimentos, logger) error`, em `organizer/mover.go`: resolve cada destino sob a pasta pessoal do usuário, cria os diretórios necessários e move os arquivos. Registra cada sucesso e um resumo da operação; se uma criação ou movimentação falhar, registra e retorna o erro.
- `nomeLivre(dir, nome) (string, error)`, em `organizer/nome.go`: função auxiliar que evita sobrescrever arquivos existentes no destino. Se o nome já estiver ocupado, procura o próximo nome livre, como `foto (2).png`, `foto (3).png` etc. Reconhece esse contador quando o nome já o possui e trata extensões compostas `.tar.*`, como `.tar.gz`.

Os destinos são relativos à pasta pessoal. Por exemplo, a regra de imagens usa `Imagens`, que resulta em `~/Imagens`; a regra de ROMs de Nintendo DS usa `Games/Roms/NDS`, que resulta em `~/Games/Roms/NDS`. A criação das pastas é automática.

### Regras de extensão atuais

As regras ficam na variável `regras` de `organizer/regras.go`:

| Categoria | Extensões | Destino relativo à pasta pessoal |
| --- | --- | --- |
| Imagens | `.png`, `.jpg`, `.jpeg`, `.gif`, `.webp` | `Imagens` |
| Vídeos | `.mp4`, `.avi`, `.mkv` | `Vídeos` |
| Documentos | `.pdf`, `.docx`, `.txt`, `.xlsx`, `.csv` | `Documentos` |
| Músicas | `.mp3`, `.wav`, `.flac` | `Músicas` |
| Comprimidos | `.zip`, `.rar`, `.7z`, `.tar`, `.gz`, `.xz` | `Comprimidos` |
| Programas | `.appimage`, `.deb`, `.rpm`, `.flatpak`, `.exe` | `Programas` |
| NDS | `.nds` | `Games/Roms/NDS` |
| GBA | `.gba` | `Games/Roms/GBA` |
| SNES | `.smc` | `Games/Roms/SNES` |
| NES | `.nes` | `Games/Roms/NES` |
| PSX | `.iso`, `.bin` | `Games/Roms/PSX` |
| 3DS | `.3ds` | `Games/Roms/3DS` |
| Switch | `.nsp`, `.xci` | `Games/Roms/Switch` |

O classificador usa a extensão retornada por `filepath.Ext`. Assim, por exemplo, `backup.tar.gz` é classificado pela extensão final `.gz`; o tratamento especial de `.tar.*` em `nomeLivre` se aplica apenas à escolha de nomes em caso de conflito no destino.

## Logs

O pacote `logging`, no diretório `logging/`, cria o arquivo de log e configura o logger estruturado baseado em `log/slog`:

- `CriarArquivoLog() (*os.File, error)` determina o diretório, cria-o se necessário e abre um arquivo novo para a execução.
- `NovoLogger(w io.Writer) *slog.Logger` cria um logger em formato texto, com nível mínimo `Debug`, escrevendo no destino recebido.
- `definirPasta` e `montarNomeArquivoLog` são auxiliares que determinam o diretório e o padrão do nome do arquivo.

Por padrão, os logs ficam em `~/.local/state/yuuko/logs/`, com nomes como `yuuko-2026-12-08_14-30-00.log`. Se a variável de ambiente `XDG_STATE_HOME` estiver definida com um caminho absoluto, os logs ficam em `$XDG_STATE_HOME/yuuko/logs/`. Um valor relativo é ignorado e o caminho padrão é usado. Durante a execução, as mensagens também são exibidas no terminal.

## Backups

O pacote `backups/` copia as pastas configuradas no pacote `regras` para uma pasta de preparação chamada `backup-DD-MM-YYYY`, dentro de `~/.local/state/yuuko/backups/` ou de `$XDG_STATE_HOME/yuuko/backups/` quando `XDG_STATE_HOME` é absoluto. Em seguida, gera o arquivo `backup-DD-MM-YYYY.zip` no mesmo diretório usando Deflate no nível máximo de compressão. Pastas configuradas que não existam são ignoradas. Links simbólicos são preservados como links no ZIP; o conteúdo apontado não é copiado. Por isso, um link pode ficar quebrado após a restauração, especialmente se apontar para um caminho absoluto ou para algo que não esteja incluído no backup. O programa emite avisos no terminal e no arquivo de log para cada link encontrado. Tipos de arquivo especiais diferentes de links simbólicos causam erro. A pasta de preparação é removida depois que o ZIP é concluído com sucesso.

## Testes

Os testes dos módulos ficam junto aos respectivos pacotes: `organizer/organizer_test.go` e `logging/logging_test.go`. Para executar todos:

```sh
go test ./...
```
