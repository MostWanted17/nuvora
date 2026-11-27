# Integração dos tokens NUVORA no frontend

## Ficheiro de destino

Copiar `nuvora-theme.css` para:

`frontend/src/css/nuvora-theme.css`

## Importação

Em `frontend/src/css/styles.css`, adicionar a importação imediatamente depois de `@import "./_variables.css";`:

```css
@import "./nuvora-theme.css";
```

A ordem é importante: os tokens NUVORA substituem os valores visuais antigos, mantendo a ponte das variáveis legadas para reduzir regressões.

## O que esta integração altera

- Cores globais e variáveis CSS antigas usadas pelo File Browser.
- Famílias tipográficas globais.
- Foco visível por teclado.
- Preferência de movimento reduzido.
- Paleta clara/escura, respeitando `:root.dark` já usado pelo projecto.

## O que não altera

- Rotas, stores Pinia, API Go, autenticação, permissões e payloads.
- Estrutura funcional de páginas e componentes.
- Política de partilha e acesso a ficheiros.

## Validação necessária no repositório de trabalho

1. `pnpm install --frozen-lockfile`
2. `pnpm run typecheck`
3. `pnpm run lint`
4. `pnpm run test`
5. `pnpm run build`
6. Verificar login, listagem, preview, modais, menus e tema escuro.

A folha importa fontes do Google Fonts. Para instalações sem acesso externo ou com exigência de privacidade, alojar os ficheiros de fonte localmente e substituir o `@import` por `@font-face`.
