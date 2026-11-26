# CLAUDE.md

Orientação para o Claude neste repositório (NUVORA).

## Repositório

- Backend Go (módulo `nuvora`) + frontend Vue em `frontend/`. O frontend compilado (`frontend/dist`) é embutido no binário.
- Interface em português (Portugal). Seguir o design system NUVORA: tokens em `frontend/src/css/nuvora-theme.css`, layout em `frontend/src/css/nuvora-design.css`, formatação pt-PT em `frontend/src/utils/format.ts`.
- Não reintroduzir o nome do projecto de origem em nada visível; o crédito legal fica só em `LICENSE` e `NOTICE`.
- Comando `nuvora`, variáveis de ambiente `NUVORA_*`.

## Verificação

- Backend: `go build ./... && go vet ./... && go test ./...`. Em Windows, `TestScopedFs` e `TestRawArchiveDoesNotManufactureTraversal` falham por assumirem caminhos POSIX; correr os testes em Linux (ver abaixo) para o resultado de referência.
- Frontend (em `frontend/`): `pnpm run typecheck && pnpm run lint && pnpm run test && pnpm run build`.
- Docker: `docker compose up -d --build`, depois abrir <http://localhost:8080>.
- Testes Go em Linux sem instalar nada: `docker run --rm -v "$PWD":/src -w /src golang:1.26-alpine go test ./...`.
