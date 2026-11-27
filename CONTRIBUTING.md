# Contribuir para a NUVORA

Obrigado pelo interesse. Este guia explica como o projecto está organizado, como
compilar e testar, e o que esperamos de uma contribuição.

## Estrutura

```
.
├── app/                  código da aplicação
│   ├── main.go, cmd/     linha de comandos (comando `nuvora`)
│   ├── http/             API HTTP (Go)
│   ├── auth/ users/ ...  autenticação, utilizadores, regras, partilhas, Lixo...
│   ├── frontend/         interface web (Vue 3 + TypeScript + Vite)
│   ├── docs/             documentação para utilizadores e administradores
│   ├── docker/           ficheiros da imagem Docker e do proxy Caddy
│   ├── Dockerfile
│   └── compose.yaml
├── .github/              CI e modelos de issues/PR
├── LICENSE, NOTICE       licença Apache 2.0 e atribuição ao File Browser
└── SECURITY.md           como reportar vulnerabilidades
```

A NUVORA é um trabalho derivado do [File Browser](https://github.com/filebrowser/filebrowser)
(ver [README](README.md#origem-file-browser)). O backend Go mantém grande parte da
arquitectura original; a interface, a identidade visual e várias funcionalidades
são novas.

## Requisitos

- [Go](https://go.dev/dl/) 1.26 ou superior
- [Node.js](https://nodejs.org/) 24 e [pnpm](https://pnpm.io/) 10
- Opcional: [Docker](https://docs.docker.com/get-docker/) e [Task](https://taskfile.dev/)

Sem instalar Go nem Node, pode compilar e correr tudo com Docker
(`docker compose up -d --build`, em `app/`).

## Compilar

```bash
cd app
task build          # frontend + binário ./nuvora
```

Ou manualmente:

```bash
cd app/frontend && pnpm install --frozen-lockfile && pnpm run build
cd .. && go build -o nuvora .
```

O frontend compilado (`frontend/dist`) é embutido no binário.

## Desenvolver

```bash
# Terminal 1: backend na porta 8080, com uma pasta de teste
cd app && go run . -r ./dados -p 8080

# Terminal 2: frontend com recarregamento automático
cd app/frontend && pnpm run dev
```

Abra o endereço indicado pelo `pnpm run dev`; os pedidos `/api` são encaminhados
para o backend.

## Testes

Antes de abrir um pull request:

```bash
cd app
go vet ./... && go test ./...
cd frontend
pnpm run typecheck && pnpm run lint && pnpm run test
```

Em Windows, dois testes Go (`TestScopedFs` e
`TestRawArchiveDoesNotManufactureTraversal`) falham porque assumem caminhos POSIX.
Corra-os em Linux, por exemplo com Docker:

```bash
cd app
docker run --rm -v "$PWD":/src -w /src golang:1.26-alpine go test ./...
```

O CI (`.github/workflows/ci.yaml`) corre o mesmo e ainda `govulncheck`,
`pnpm audit` e a compilação da imagem Docker.

## Convenções

- **Interface em português de Portugal.** Textos em `frontend/src/i18n/pt-pt.json`;
  datas e tamanhos com `frontend/src/utils/format.ts`.
- **Design system NUVORA:** tokens em `frontend/src/css/nuvora-theme.css`, layout em
  `frontend/src/css/nuvora-design.css`.
- Mensagens de commit curtas e descritivas; um tema por pull request.
- Alterações de segurança: inclua testes que mostrem o ataque a falhar.
- Novas dependências só quando necessárias, e sem vulnerabilidades conhecidas.

## Documentação

A documentação está em [`app/docs`](app/docs) em Markdown. A referência da linha de
comandos (`app/docs/cli`) é gerada a partir do código:

```bash
cd app && task docs:cli:generate
```

## Traduções

Os ficheiros estão em `app/frontend/src/i18n` e editam-se directamente. O português
de Portugal é a língua principal; as outras línguas vêm do projecto original e podem
ter textos novos por traduzir (aparecem em inglês).

## Novo método de autenticação

Implemente a interface `Auther` em [`app/auth`](app/auth/auth.go), registe-a no
analisador de configuração (`app/cmd/config.go`) e em `authBackend.Get`
(`app/storage/bolt/auth.go`).

## Código de conduta

Ao participar aceita o [Código de Conduta](CODE_OF_CONDUCT.md).
