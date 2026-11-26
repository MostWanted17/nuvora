# NUVORA — Entrega consolidada

## Estrutura
- `app/`: código-fonte do NUVORA.
- `DOCUMENTACAO_NUVORA/`: relatórios das fases, design system e notas de integração.

## Arrancar (Docker)
Na pasta `app`:
```bash
docker compose up -d --build
docker compose logs nuvora   # código da configuração inicial (primeiro administrador)
```
Abrir <http://localhost:8080>. Os ficheiros geridos ficam em `app/dados`.

## Estado
- Design NUVORA (mockup "Os meus ficheiros") aplicado: barra lateral, cabeçalho de página, tabela de ficheiros, login, ícones e formatos pt-PT.
- Marca NUVORA em toda a interface, comando (`nuvora`), configuração (`NUVORA_*`) e documentação. O crédito ao projecto de origem fica apenas em `LICENSE` e `NOTICE`, como exige a licença Apache-2.0.
- Recentes, Com estrela, Lixo, coluna Proprietário e Acesso rápido implementados (backend + interface).
- Fase 8 (segurança): correcções de código feitas (sessões revogáveis, cabeçalhos de segurança, contentor endurecido, dependências sem vulnerabilidades conhecidas, backup/restauro testados). Antes de produção, seguir `app/docs/producao.md` (reverse proxy com HTTPS, contas, cópias cifradas). Falta um teste de intrusão independente e a aceitação formal dos riscos residuais.

## Testes
Frontend (em `app/frontend`): `pnpm install --frozen-lockfile && pnpm run typecheck && pnpm run lint && pnpm run test && pnpm run build`

Backend (em Linux, ou via Docker):
```bash
docker run --rm -v "$PWD":/src -w /src golang:1.25-alpine go test ./...
```
