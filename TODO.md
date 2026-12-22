# O que fazer a seguir

## O que já temos até agora
O programa é capaz de olhar a pasta de downloads, contar quantos arquivos por extensão há,
classificar para onde cada um deve ser movido baseado em um array de regras, decidir renomear
quando necessário, e então mover cada arquivo para a pasta designada nas regras. O programa 
também gera arquivos de logs a cada execução.

## O que deve ser feito agora
A ideia agora é implementar um sistema de backups no programa. A função de backups irá cobrir as pastas para onde o programa atualmente move arquivos, que são basicamente as pastas padrão de mídia do linux (imagens, vídeos, etc) mais as pastas de Programas e comprimidos. A lista completa de pastas ficará em uma struct no arquivo de regras. Como os backups terão um módulo dedicado, talvez seja interessante separar as regras do módulo organizer e deixá-las em um módulo proprio usado por todo o programa. Os backups serão compressões das pastas em formato zip, usando a máxima compressão possível. Para evitar lentidão a cada execução do programa, os backups não serão feitos em toda execução, mas sim uma vez por semana. Uma vez na primeira execução e então uma checagem de data a cada execução, realizando backups novamente apenas quando houver passado uma semana. Essa função poderá ser desativada, quando chegarmos na parte de fazer o programa aceitar comandos via terminal.

Passo a passo do que devemos fazer agora, o agente de IA pode sugerir alterações se achar que estas não são as melhores abordagens:
#### Módulo de regras
- [ok] remover o regras.go do módulo organizer e colocar num novo módulo de regras que atenderá todo o programa (dê sua opinião sobre isso)
- [ok] Adicionar as regras referentes aos backups
- [ok] Atualizar o restante do programa par utilizar as regras vindas do módulo regras, não mais do módulo organizer
#### Módulo de backups
- [ok] Criar o módulo de backups com arquivos separando cada tipo de função
- [ok] Criar função que copia todas as pastas listadas nas regras para uma pasta temporária em `regras.PegarCaminhoBackups()/backup-dd-MM-YYYY`
- [ok] Comprimir esta pasta em um zip, com a máxima compressão possível
- [ok] Criar funções que checam o tamanho total das pastas a serem salvas no backup e a quantidade de espaço livre no disco.
- [ok] Cancelar backup: se o espaço livre no disco não for pelo menos 5GB superior ao tamanho total das pastas a serem salvas, o backup não será feito. O programa deve avisar ao usuário, por mensagem no terminal e por logs, que o backup não pode ser feito por falta de espaço. Isso não é erro e o programa não deve fechar por isso, é apenas o cancelamento de uma de suas funções, o programa ainda vai encerrar com status de sucesso.
- [ok] Realizar backup: Se houver espaço, o backup é compactado diretamente em um ZIP com nível 8 de compressão, sem criar pasta temporária. A preservação de links simbólicos foi mantida.


## Coisas pra lembrar amanhã
- fazer o backup só uma vez por semana e deletar o anterior
- analisar a situação dos logs, talvez seja melhor diminuir a parede de texto, especialmente no backup que cita cada arquivo indivualmente em uma linha. Mas isso ainda tem que ser decidido.