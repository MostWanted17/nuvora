# NUVORA — Fase 7: Responsividade e experiência mobile

## Objectivo
Aprimorar a experiência em smartphones, tablets e ecrãs compactos, mantendo a navegação e os fluxos existentes do File Browser.

## Alterações incluídas
- Nova camada `frontend/src/css/nuvora-responsive.css`, carregada depois das regras mobile existentes.
- Breakpoints para desktop compacto/tablet (1024px), mobile (736px) e telefones pequenos (450px).
- Sidebar em drawer com overlay e suporte para safe areas.
- Alvos de toque com pelo menos 44px em controlos principais.
- Melhorias de overflow para listagem, breadcrumbs e conteúdo.
- Grelha adaptável e simplificação da listagem em ecrãs estreitos.
- Campos de formulário com tamanho de texto adequado para evitar zoom automático no iOS.
- Suporte a `prefers-reduced-motion`.
- Testes unitários de contrato CSS em `nuvora-responsive.test.ts`.

## Delimitação
Esta fase altera apenas CSS e testes de presença das regras. Não altera APIs, autenticação, permissões, stores ou operações de ficheiros. A navegação mobile continua a depender do mecanismo de sidebar já existente.

## Aplicação
Extrair o patch na raiz do repositório, preservando os caminhos. Fazer backup antes de substituir ficheiros.

## Validação
Na pasta `frontend`:

```bash
pnpm install --frozen-lockfile
pnpm run typecheck
pnpm run lint
pnpm run test
pnpm run build
```

Testes manuais em 320px, 375px, 390px, 768px, 1024px e 1440px:
1. Abrir e fechar sidebar e confirmar que o overlay não bloqueia a navegação após fechar.
2. Navegar em pastas profundas e verificar breadcrumbs.
3. Listar ficheiros em lista e grelha, incluindo nomes longos.
4. Abrir menus, modais, preview, editor e partilha.
5. Testar upload e barra de selecção em ecrãs pequenos.
6. Verificar orientação horizontal, safe areas e tema escuro.
7. Confirmar ausência de scroll horizontal global involuntário.

## Estado de qualidade
Os testes e o build não foram executados nesta sessão. Esta entrega está preparada para validação no ambiente de desenvolvimento, não certificada para produção.
