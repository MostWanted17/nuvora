# NUVORA — Fase 3: Estrutura principal

Este patch aplica a primeira camada de identidade NUVORA sobre o frontend Vue 3 existente, preservando as rotas, stores Pinia, chamadas à API e regras de autorização.

## Ficheiros incluídos

- `frontend/src/components/Sidebar.vue` — sidebar reestruturada com marca NUVORA, navegação existente, perfil, armazenamento e créditos.
- `frontend/src/components/header/HeaderBar.vue` — marca NUVORA no cabeçalho, mantendo slots e acções existentes.
- `frontend/src/css/nuvora-theme.css` — tokens do Design System da Fase 2.
- `frontend/src/css/nuvora-layout.css` — estilos da estrutura principal e breakpoints responsivos.
- `frontend/src/css/styles.css` — imports das folhas NUVORA.

## Aplicação

Extrair o ZIP na raiz do repositório File Browser, preservando a estrutura de pastas e permitindo substituir os ficheiros indicados.

## O que foi preservado

- Rotas existentes (`/files`, `/settings`, `/login`, `/share`).
- Permissões `create` e `admin` para mostrar acções administrativas.
- Acções existentes de criar pasta, criar ficheiro, logout, ajuda e navegação para configurações.
- Consulta de utilização do armazenamento através da API actual.
- Slots e acções do `HeaderBar` usados pelas páginas existentes.
- Atribuição ao projecto open source File Browser no rodapé da sidebar.

## Limitações conhecidas

- O menu não adiciona Recentes, Favoritos ou Lixeira porque estas rotas não foram confirmadas no router original.
- A pesquisa continua a utilizar o componente Search existente.
- O alternador de tema continua a depender das preferências e mecanismos já existentes; não foi introduzido um controlo que altere apenas o tema em memória sem persistência.
- O nome do separador do navegador continua a ser obtido da configuração `window.FileBrowser.Name` do backend.

## Validação

A validação automatizada não foi executada neste ambiente: o projecto exige Node.js >= 24 e pnpm >= 10; o ambiente de trabalho disponibilizou Node.js 22.16, não tinha pnpm nem `node_modules`, e o acesso ao registry npm falhou. Executar no ambiente de desenvolvimento:

```bash
pnpm install --frozen-lockfile
pnpm run typecheck
pnpm run lint
pnpm run test
pnpm run build
```

Depois validar manualmente login, sidebar desktop/mobile, criação de pasta/ficheiro, pesquisa, menu de acções, configurações, breadcrumbs e tema claro/escuro.
