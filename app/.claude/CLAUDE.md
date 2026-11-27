# CLAUDE.md

Orientação para o Claude neste repositório (NUVORA).

## Repositório

- Backend Go (módulo `nuvora`) + frontend Vue em `frontend/`. O frontend compilado (`frontend/dist`) é embutido no binário.
- Interface em português (Portugal) por omissão; todos os textos visíveis vêm de `frontend/src/i18n` (chaves `nuvora.*` em `pt-pt.json`, `en.json` e `pt-br.json`), nunca escritos directamente nos componentes. Seguir o design system NUVORA: tokens em `frontend/src/css/nuvora-theme.css`, layout em `frontend/src/css/nuvora-design.css`, formatação pt-PT em `frontend/src/utils/format.ts`.
- A interface não mostra o nome do projecto de origem (File Browser). A documentação (`README.md`, `NOTICE`, `CONTRIBUTING.md`, `SECURITY.md`) explica abertamente que a NUVORA deriva do File Browser; manter essa explicação correcta.
- Documentação para utilizadores em `docs/` (pt-PT); ficheiros de comunidade (`LICENSE`, `NOTICE`, `SECURITY.md`, `CONTRIBUTING.md`) na raiz do repositório, um nível acima.
- Comando `nuvora`, variáveis de ambiente `NUVORA_*`.

## Verificação

- Backend: `go build ./... && go vet ./... && go test ./...`. Em Windows, `TestScopedFs` e `TestRawArchiveDoesNotManufactureTraversal` falham por assumirem caminhos POSIX; correr os testes em Linux (ver abaixo) para o resultado de referência.
- Frontend (em `frontend/`): `pnpm run typecheck && pnpm run lint && pnpm run test && pnpm run build`.
- Docker: `docker compose up -d --build`, depois abrir <http://localhost:8080>.
- Testes Go em Linux sem instalar nada: `docker run --rm -v "$PWD":/src -w /src golang:1.26-alpine go test ./...`.
