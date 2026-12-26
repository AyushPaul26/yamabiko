<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/assets/logo-dark.svg">
    <img alt="yamabiko, uma montanha com duas orelhas e a boca aberta" src="docs/assets/logo-light.svg" width="420">
  </picture>
</p>

<p align="center"><b>Conecte a qualquer servidor MCP. Chame. Veja cada palavra.</b></p>

<p align="center">Um app de desktop e um comando, para quem escreve servidores e clientes MCP.<br><a href="README.md">English</a></p>

<p align="center">
  <a href="https://github.com/Joaopedroaquino/yamabiko/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/Joaopedroaquino/yamabiko/actions/workflows/ci.yml/badge.svg?branch=main"></a>
  <a href="https://github.com/Joaopedroaquino/yamabiko/releases/latest"><img alt="Release" src="https://img.shields.io/github/v/release/Joaopedroaquino/yamabiko?color=E8452C"></a>
  <a href="https://pkg.go.dev/github.com/Joaopedroaquino/yamabiko"><img alt="Go reference" src="https://pkg.go.dev/badge/github.com/Joaopedroaquino/yamabiko.svg"></a>
  <a href="LICENSE"><img alt="Apache 2.0" src="https://img.shields.io/badge/license-Apache_2.0-15171B"></a>
</p>

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/assets/call-dark.png">
    <img alt="O app: servidores à esquerda, as ferramentas de um deles, um formulário feito do schema de uma ferramenta, a resposta, e todas as mensagens embaixo" src="docs/assets/call-light.png" width="860">
  </picture>
</p>

Um cliente e um servidor conversam, e você não vê nenhum dos lados. Quando algo dá errado, você adivinha.

O Yamabiko anota o que eles dizem. Isso é uma **fita**: um arquivo de texto, uma mensagem por linha, exatamente como foi dita. O resto vem dela.

- **Veja.** Cada mensagem, nos dois sentidos, com o tempo que levou. Também o que uma biblioteca esconderia.
- **Repita.** Uma fita pode ser um servidor. Seu cliente funciona sem o de verdade.
- **Compare.** Faça as mesmas perguntas amanhã, e veja quais respostas mudaram. Isso é um teste, e ninguém precisou escrevê-lo.

## Experimente

Com Go e Node, isto abre o app com uma casa de chá, um servidor pequeno que tem uma coisa de cada tipo:

```bash
git clone https://github.com/Joaopedroaquino/yamabiko && cd yamabiko && make demo
```

## Instalação

O app está nas [versões](https://github.com/Joaopedroaquino/yamabiko/releases/latest), para macOS, Windows e Linux. Ele não é assinado com um certificado pago, então, na primeira vez, o macOS e o Windows perguntam se você confia nele. No macOS, a resposta fica em Ajustes do Sistema, Privacidade e Segurança.

Só o comando, com Go:

```bash
go install github.com/Joaopedroaquino/yamabiko/cmd/yamabiko@latest
```

## O app

- **Um projeto é um arquivo com `mcpServers`.** O Claude Code, o Claude Desktop e o Cursor já usam esse formato, então não há nada para importar. Guarde no repositório, e o time tem os mesmos servidores.
- **Cada ferramenta vira um formulário**, ou JSON, se preferir. Ele diz o que não cabe no schema, e ainda deixa enviar. Um servidor também precisa ser testado com valores errados.
- **Quando um servidor pergunta algo no meio de uma chamada**, a pergunta chega a você.
- **Segredos ficam fora do arquivo.** Escreva `${API_KEY}`, e o valor fica cifrado no seu computador.
- **Fala MCP 2026-07-28 e as versões anteriores**, por entrada e saída padrão ou HTTP, e faz login com OAuth.

`⌘K` vai a qualquer lugar. `⌘↵` envia. No Windows e no Linux, é `Ctrl`.

## Veja o que o Claude diz ao seu servidor

Ponha `yamabiko listen --` antes do comando do servidor, na configuração de qualquer cliente:

```json
{
  "mcpServers": {
    "meu": { "command": "yamabiko", "args": ["listen", "--", "npx", "-y", "meu-servidor"] }
  }
}
```

Ninguém percebe. Os bytes passam como vieram, e a fita aparece no app enquanto eles conversam.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/tape-dark.png">
  <img alt="A fita de outro programa que falou com o servidor, e as perguntas feitas de novo: uma igual, nenhuma diferente" src="docs/assets/tape-light.png" width="860">
</picture>

## O comando

Tudo o que o app faz com uma fita, sem janela. O servidor vai depois dos dois traços. É um comando ou um endereço.

```bash
yamabiko look -- npx -y meu-servidor                               # o que ele tem
yamabiko call forecast '{"city":"Kyoto"}' --tape kyoto.jsonl -- npx -y meu-servidor
yamabiko check kyoto.jsonl -- npx -y meu-servidor                  # alguma resposta mudou?
yamabiko echo kyoto.jsonl                                          # seja esse servidor
```

O `check` sai com 1 quando algo está diferente, então funciona no CI. Uma resposta que tem a hora muda sempre: use `--ignore 'content[*].text'`, ou `--shape` para comparar só os campos e os tipos.

Um servidor que ainda não existe é uma fita escrita à mão. [Esta](examples/weather.jsonl) tem sete linhas.

## O que ele não faz

- **O `listen` só conhece servidores que são um comando.** Os de HTTP, por enquanto, não.
- **Uma fita tem o que foi dito.** Se uma ferramenta responde com uma senha, ela está na fita. Leia antes de compartilhar. O [SECURITY.md](SECURITY.md) diz o que fica de fora.
- **O `check` pergunta de novo de verdade.** Uma ferramenta que envia um e-mail envia outro.
- **O `echo` só sabe o que ouviu.** Para outra pergunta, ele avisa.
- **Um login dura o tempo da conexão.** Nada dele vai para o disco.
- **Não há um modelo dentro.** Ele mostra o que o seu servidor faz, e não quão bem um modelo o usa. O [MCPJam](https://github.com/MCPJam/inspector) faz isso.

O [MCP Inspector](https://github.com/modelcontextprotocol/inspector) é a ferramenta oficial, e basta o `npx` para rodar. Use para uma olhada rápida. O Yamabiko é para quando você quer guardar o que viu.

## Ajude

O Yamabiko é novo. A melhor ajuda é um servidor que ele não entende: [abra uma issue](https://github.com/Joaopedroaquino/yamabiko/issues/new/choose) com a fita. Pode ser em português. O [CONTRIBUTING.md](CONTRIBUTING.md) diz por onde começar, e o [AGENTS.md](AGENTS.md) diz o mesmo a quem programa com um agente.

## O nome

_Yamabiko_ é o eco da montanha em japonês, e também a pequena criatura que, diziam, respondia. Ela devolve o que ouve, e não acrescenta nada.

[Apache 2.0](LICENSE)
