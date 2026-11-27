# NUVORA — Design System v1.0

**Estado:** Base visual consolidada para implementação  
**Origem:** `file_browser_design_system.md` e mockup `Os meus ficheiros — painel principal`, exportados do Google Stitch.  
**Aplicação:** File Browser (Vue 3 + TypeScript), sem alteração dos contratos da API.

## 1. Princípios da marca

- Fiável, precisa, simples e discreta.
- Interface SaaS empresarial, minimalista e orientada à gestão de ficheiros.
- Azul NUVORA para acções primárias, navegação activa e foco.
- Superfícies claras e neutros frios; modo escuro em tons slate/navy, nunca preto puro.
- Bordas finas e hierarquia por superfícies; sombras apenas em elementos flutuantes.
- Idioma principal: Português (Portugal), `pt-PT`.

## 2. Cores

### Marca

| Token | Valor | Utilização |
|---|---|---|
| `--nv-primary` | `#004AC6` | Acções primárias, navegação activa |
| `--nv-primary-strong` | `#2563EB` | Estados activos e realce |
| `--nv-accent` | `#60A5FA` | Realces secundários |
| `--nv-canvas` | `#FAF8FF` | Fundo da aplicação |
| `--nv-surface` | `#FFFFFF` | Cartões, tabelas e modais |
| `--nv-sidebar` | `#F3F3FE` | Fundo da navegação lateral |
| `--nv-text` | `#191B23` | Texto principal |
| `--nv-muted` | `#434655` | Texto secundário |
| `--nv-border` | `#C3C6D7` | Bordas e divisórias |

### Semânticas e tipos de ficheiro

| Token | Valor |
|---|---|
| `--nv-success` | `#15803D` |
| `--nv-warning` | `#B45309` |
| `--nv-error` | `#BA1A1A` |
| `--nv-file-pdf` | `#DC2626` |
| `--nv-file-doc` | `#2563EB` |
| `--nv-file-sheet` | `#16A34A` |
| `--nv-file-slide` | `#EA580C` |
| `--nv-file-media` | `#7C3AED` |
| `--nv-file-archive` | `#CA8A04` |

## 3. Tipografia

A especificação exportada do Stitch define:

- **Mulish:** títulos e cabeçalhos.
- **Radio Canada Big:** corpo, navegação, botões e metadados.
- **Red Hat Mono:** caminhos, tamanhos, datas tabulares e código.

Usar `Inter` apenas se a equipa decidir formalmente substituir a tipografia do ficheiro de design. Para esta primeira implementação, manter as famílias originais do Stitch garante fidelidade ao artefacto exportado.

## 4. Escala e layout

- Grelha de espaçamento: múltiplos de 4 px.
- Sidebar desktop: 256 px, recolhível para 72 px.
- Header superior: 64 px, sticky.
- Margem de conteúdo desktop: 24–32 px.
- Margem mobile: 16 px.
- Cantos: 6, 10, 12, 14 e 18 px; pill apenas em avatares e indicadores.
- Bordas padrão: 1 px.
- Sombras discretas apenas em menus, popovers, drawers e modais.

## 5. Movimento e acessibilidade

- Mudança de estado: 120 ms, `ease-out`.
- Entrada de superfície: 220 ms, `cubic-bezier(0.2, 0, 0, 1)`.
- Saída: 150 ms, `cubic-bezier(0.3, 0, 1, 1)`.
- Respeitar `prefers-reduced-motion`.
- Foco visível por teclado; contraste adequado; não depender apenas da cor para comunicar estados.

## 6. Vocabulário pt-PT

Usar: “Carregar ficheiros”, “Transferir”, “Nova pasta”, “Partilhar”, “Mudar o nome”, “Mover”, “Eliminar”, “Última modificação”, “Os meus ficheiros”.

Datas em formato local e horas de 24 horas. Tamanhos com vírgula decimal (ex.: `2,4 MB`).

## 7. Componentes e estratégia de integração

| Componente/área actual | Estratégia NUVORA |
|---|---|
| `components/Sidebar.vue` | Adaptar visual e navegação; preservar lógica e permissões |
| `components/header/HeaderBar.vue` | Adaptar para header de 64 px, pesquisa e acções |
| `components/Breadcrumbs.vue` | Reestilizar e preservar rotas |
| `components/Search.vue` | Reestilizar; preservar pesquisa/API |
| `components/files/ListingItem.vue` | Adaptar para linha/cartão e estados de selecção |
| `components/ContextMenu.vue` | Reestilizar; preservar acções existentes |
| `components/prompts/*` | Padronizar modais sem alterar contratos |
| `views/Files.vue` e `views/files/FileListing.vue` | Evoluir para dashboard/listagem; preservar stores |
| `views/Login.vue` | Aplicar identidade NUVORA; preservar autenticação |
| `views/Share.vue` | Aplicar branding; preservar autorização e links |
| `views/Settings.vue` e `views/settings/*` | Reorganizar visualmente; preservar permissões |
| `css/*.css` | Introduzir tokens e migrar por área, evitando reescrita global |

## 8. Regras de implementação

1. Não alterar endpoints, payloads, stores ou permissões nesta fase.
2. Não simular capacidades que o backend não disponibiliza.
3. Não remover avisos de licença, copyright ou atribuição exigidos.
4. Migrar CSS progressivamente, por componente/área.
5. Manter compatibilidade com os seletores e variáveis antigas durante a migração.
6. Testar claro/escuro, mobile, teclado e estados de erro/vazio/carregamento.

## 9. Critério de conclusão da Fase 2

- Tokens de marca definidos e importados.
- Tipografia e escala documentadas.
- Tema claro/escuro consistente.
- Componentes existentes mapeados para a nova identidade.
- Regras de migração e acessibilidade documentadas.
- Build e testes existentes sem regressões após a integração no repositório de trabalho.
