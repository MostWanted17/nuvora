# NUVORA — Fase 4: Gestão de ficheiros e pastas

## Objectivo
Modernizar a apresentação da listagem de ficheiros e pastas sem alterar os contratos da API, os stores Pinia ou a lógica operacional do File Browser.

## Alterações incluídas
- Nova camada CSS `nuvora-files.css` para a experiência de listagem.
- Cartões de ficheiros e pastas com hierarquia visual, ícones e estados hover/focus.
- Vista em grelha com cartões responsivos.
- Vista em lista com cabeçalho, colunas e separadores mais claros.
- Destaque de selecção múltipla.
- Estados vazios e de carregamento alinhados com a marca.
- Ajustes para tema escuro e ecrãs móveis.
- Importação da nova folha de estilos após os estilos legados de listagem.

## Preservado
- `FileListing.vue` e a lógica de ordenação.
- `ListingItem.vue` e os eventos de selecção, teclado, drag-and-drop e menu contextual.
- API de ficheiros, upload TUS e download.
- Permissões e verificações do backend.
- Modos de visualização existentes (`list`, `mosaic`, `mosaic gallery`).

## Ficheiros do patch
- `frontend/src/css/nuvora-files.css` (novo)
- `frontend/src/css/styles.css` (import da nova folha)

## Aplicação
Extrair o ZIP na raiz do repositório File Browser/NUVORA, preservando os caminhos. Fazer backup dos ficheiros antes de substituir.

## Validação obrigatória no ambiente de desenvolvimento
O ambiente de trabalho desta sessão não tem Node.js 24 nem pnpm 10 instalados e não contém `node_modules`; por isso, não foi possível executar build/typecheck/lint/testes.

Na pasta `frontend` executar:

```bash
pnpm install --frozen-lockfile
pnpm run typecheck
pnpm run lint
pnpm run test
pnpm run build
```

Validar manualmente:
1. Navegação entre pastas e breadcrumbs.
2. Alternância entre lista, grelha e galeria.
3. Ordenação por nome, tamanho e data.
4. Selecção simples e múltipla.
5. Menu contextual e operações conforme permissões.
6. Upload por botão e drag-and-drop.
7. Download, preview, mover, copiar, renomear e eliminar.
8. Tema claro/escuro e resoluções mobile.

## Limites desta entrega
Esta fase moderniza a apresentação da listagem e dos estados visuais. Não adiciona funcionalidades sem suporte identificado, como Recentes, Favoritos ou Lixeira. Também não altera o backend.
