# Instruções para agentes de IA

## Sobre o projeto
Yuuko é um software de organização de arquivos. Ao ser executado, ele escaneia a pasta Downloads (ou outra
pasta, se assim definido) e move seus arquivos para outras pastas a depender de sua extensão.

## Linguagem e estrutura
- Projeto feito na linguagem Go
- Separado em módulos dedicados a cada funcionalidade; a funcionalidade de mover arquivos
vai num módulo e a de gerar logs vai em outro
- O ponto de partida do programa é o main.go

## Práticas que você deve seguir
- Mantenha a mesma estrutura que o projeto já possui
- Cada módulo deve ter um arquivo de testes
- Ao criar ou fazer qualquer alteração em um módulo, sempre crie ou edite o arquivo moduleName_test.go
e gere ao menos um teste para cada funcionalidade nova no módulo.
- Também edite testes anteriormente gerados se as funções que eles testam sofrerem alterações
- Comente em cada função e struct, sempre em português
- Sempre avise o desenvolvedor, por texto no chat ou comentários, quando um novo código requerer a instalação
de novos pacotes via internet