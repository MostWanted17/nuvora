# NUVORA — Entrega consolidada

## Estrutura
- `filebrowser-master/`: código-fonte do NUVORA (o nome da pasta é histórico).
- `DOCUMENTACAO_NUVORA/`: relatórios das fases, design system e notas de integração.

## Arrancar (Docker)
Na pasta `filebrowser-master`:
```bash
docker compose up -d --build
docker compose logs nuvora   # palavra-passe inicial do utilizador "admin"
```
Abrir <http://localhost:8080>. Os ficheiros geridos ficam em `filebrowser-master/dados`.

## Estado
- Design NUVORA (mockup "Os meus ficheiros") aplicado: barra lateral, cabeçalho de página, tabela de ficheiros, login, ícones e formatos pt-PT.
- Marca NUVORA em toda a interface, comando (`nuvora`), configuração (`NUVORA_*`) e documentação. O crédito ao projecto de origem fica apenas em `LICENSE` e `NOTICE`, como exige a licença Apache-2.0.
- Recentes, Com estrela, Lixo, coluna Proprietário e Acesso rápido implementados (backend + interface).
- A remediação de segurança da Fase 8 continua por fazer; ver `filebrowser-master/SECURITY.md`. Não usar em produção antes disso.

## Testes
Frontend (em `filebrowser-master/frontend`): `pnpm install --frozen-lockfile && pnpm run typecheck && pnpm run lint && pnpm run test && pnpm run build`

Backend (em Linux, ou via Docker):
```bash
docker run --rm -v "$PWD":/src -w /src golang:1.25-alpine go test ./...
```
