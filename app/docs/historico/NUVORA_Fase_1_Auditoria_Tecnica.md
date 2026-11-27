# NUVORA — Fase 1: Auditoria técnica inicial

Data: 24 de Novembro de 2026  
Base analisada: `filebrowser-master.zip` e `stitch_modern_cloud_file_browser_redesign.zip`

## 1. Resumo executivo

O projecto fornecido é o File Browser, com backend em Go e frontend em Vue 3 + TypeScript. O frontend já contém uma base funcional considerável para gestão de ficheiros, autenticação, partilhas, utilizadores, configurações, pesquisa, pré-visualização e edição. A recomendação é preservar a arquitectura e os contratos da API na primeira fase de modernização visual, evitando reescrever o backend sem necessidade.

**Atenção crítica:** o próprio README e SECURITY.md do snapshot informam que o projecto foi arquivado em 2026-09-01 e que não receberá correcções de segurança. O README destaca duas classes de problemas conhecidas e não corrigidas: execução de comandos/hooks e gestão de sessões/JWT. Portanto, a NUVORA não deve ser exposta directamente à Internet nem tratada como pronta para produção apenas por trocar a interface. É necessária uma avaliação e mitigação de segurança antes do lançamento.

## 2. Tecnologias identificadas

### Backend
- Go; `go.mod` declara `go 1.25.0`.
- Router HTTP: `github.com/gorilla/mux`.
- Persistência principal: Storm / BoltDB (`github.com/asdine/storm/v3`, `go.etcd.io/bbolt`).
- Sistema de ficheiros abstracto: Afero.
- Autenticação JWT (`github.com/golang-jwt/jwt/v5`).
- Configuração: Viper.
- Uploads segmentados: protocolo TUS, com cache de uploads.
- Redis é suportado como dependência para cache de uploads.

### Frontend
- Vue 3 + TypeScript.
- Vite 8.
- Pinia para estado.
- Vue Router 5.
- Vue I18n 11; existem traduções `pt-pt.json` e `pt-br.json`.
- pnpm 10; Node mínimo declarado: 24.
- Editor Ace, visualização de PDF/imagem/vídeo/EPUB/CSV e cliente TUS.
- CSS próprio em `frontend/src/css`; não foi identificado Tailwind como dependência do frontend.

## 3. Estrutura principal

- `auth/`: métodos e hooks de autenticação.
- `cmd/`: CLI, configuração, gestão de utilizadores e regras.
- `files/`, `fileutils/`: operações e abstrações de ficheiros.
- `http/`: handlers e endpoints HTTP/API.
- `settings/`: configuração global, branding e defaults.
- `share/`: modelo e armazenamento de links de partilha.
- `users/`: modelo de utilizador, permissões e armazenamento.
- `frontend/src/api/`: clientes da API.
- `frontend/src/components/`: componentes Vue reutilizáveis.
- `frontend/src/stores/`: stores Pinia.
- `frontend/src/views/`: páginas e vistas.
- `frontend/src/i18n/`: traduções.
- `branding/`: branding original do projecto.

## 4. Rotas de frontend identificadas

- `/login`
- `/files/:path*`
- `/share/:path*`
- `/settings/profile`
- `/settings/shares`
- `/settings/global`
- `/settings/users`
- `/settings/users/:id`
- páginas de erro: `/403`, `/404`, `/500`

O router protege páginas autenticadas e verifica a permissão de administrador para configurações globais e gestão de utilizadores.

## 5. API existente identificada

| Grupo | Rotas principais | Uso no produto |
|---|---|---|
| Autenticação | `/api/login`, `/api/signup`, `/api/renew` | Login, registo e renovação |
| Utilizadores | `/api/users` e `/api/users/{id}` | Listar, criar, consultar, actualizar e eliminar utilizadores |
| Recursos | `/api/resources` | Listar, criar, actualizar, eliminar e mover/copiar recursos |
| Recursos recursivos | `/api/resources/recursive` | Listagem recursiva |
| Upload TUS | `/api/tus` | Upload segmentado/resumível |
| Armazenamento | `/api/usage` | Uso de espaço por directório |
| Partilhas | `/api/shares`, `/api/share` | Listar, criar, consultar e eliminar partilhas |
| Configurações | `/api/settings` | Ler e actualizar configurações |
| Conteúdo bruto | `/api/raw` | Transferência de ficheiros/arquivos |
| Pré-visualização | `/api/preview/{size}/{path}` | Thumbnails e previews |
| Pesquisa | `/api/search` | Pesquisa de ficheiros |
| Legendas | `/api/subtitle` | Legendas para media |
| Público | `/api/public/dl`, `/api/public/share` | Acesso público a partilhas |
| Comandos | `/api/command` | Execução de comandos; funcionalidade sensível |

A API está implementada no backend em `http/http.go`. O frontend já contém clientes correspondentes em `frontend/src/api/`.

## 6. Funcionalidades existentes que devemos preservar

- Autenticação e fluxo de login.
- Navegação por directórios.
- Visualização em lista e mosaico/grelha.
- Upload normal e upload TUS segmentado.
- Download individual e múltiplo/arquivo.
- Criar ficheiros e pastas.
- Renomear, mover, copiar e eliminar.
- Pesquisa.
- Pré-visualização de vários formatos.
- Editor de texto/código com Ace.
- Partilha por link, incluindo expiração e protecção por palavra-passe.
- Gestão de utilizadores.
- Permissões e regras por utilizador/directório.
- Configurações globais e perfil.
- Indicador de utilização de armazenamento.
- Internacionalização.

## 7. Modelo de permissões

O backend define as permissões `Admin`, `Execute`, `Create`, `Rename`, `Modify`, `Delete`, `Share` e `Download`. A interface nova deve continuar a esconder/desactivar acções de acordo com estas permissões, mas a autorização efectiva deve permanecer sempre no backend.

## 8. Branding existente e estratégia NUVORA

O projecto já possui suporte de branding através de `settings.Branding`, com campos `Name`, `DisableExternal`, `DisableUsedPercentage`, `Files`, `Theme` e `Color`. O frontend obtém nome e logótipo através de variáveis injectadas em `window.FileBrowser`, e o logótipo está actualmente associado a `/static/img/logo.svg`.

Isto permite iniciar o rebranding com risco relativamente baixo: nome, logótipo, favicon, cores, textos, título do browser, manifest e créditos. Devemos manter os avisos de licença e atribuição Apache 2.0 e identificar ficheiros modificados quando redistribuirmos o fork.

## 9. Integração do Stitch

O ZIP do Stitch contém:
- `file_browser_design_system.md` — tokens e regras visuais.
- `os_meus_ficheiros_painel_principal/code.html` — protótipo HTML do dashboard.

O Design System especifica azul principal `#004AC6`, azul secundário `#2563EB`, superfícies claras, tipografia Mulish / Radio Canada Big / Red Hat Mono e ícones Lucide. O HTML exportado carrega Tailwind via CDN. Recomendação: não integrar o HTML exportado como aplicação paralela nem depender do Tailwind CDN em produção. Extrair os tokens e reconstruir os componentes no Vue/CSS já existente.

## 10. Riscos e decisões técnicas

### Bloqueador de segurança
O snapshot declara explicitamente que o File Browser foi arquivado em 2026-09-01 e que não receberá correcções. O README alerta para:
1. Runner e hooks de execução de comandos com histórico de vulnerabilidades; manter desactivados.
2. Sessões JWT auto-contidas sem revogação efectiva até expiração; tokens comprometidos podem continuar válidos até expirarem.
3. Não expor o serviço directamente à Internet; usar reverse proxy com TLS e autenticação adicional.
4. Executar em container, sem privilégios, e montar apenas os directórios necessários.

Antes de produção, realizar revisão de segurança, limitar a superfície exposta e decidir se o backend será mantido como base temporária ou se será necessário substituir/refactorizar componentes críticos.

### Compatibilidade de toolchain
O projecto declara Go 1.25, Node >=24 e pnpm >=10. A implementação deve respeitar estas versões para evitar problemas de build.

### Não confundir mockup com funcionalidade
Elementos dos mockups como recentes/favoritos, QR Code, storage plan/upgrade e algumas opções de partilha/administração não devem ser apresentados como funcionalidades existentes sem confirmação. Cada elemento deve ser classificado como existente, adaptável ou novo.

## 11. Matriz preliminar: preservar, adaptar, desenvolver

| Área | Classificação | Observação |
|---|---|---|
| Login | Adaptar | Fluxo existente; redesenhar UI |
| Dashboard | Adaptar | Dados reais disponíveis; cartões precisam de composição |
| Navegador lista/grelha | Adaptar | Lista/mosaico já existem |
| Breadcrumbs | Preservar/adaptar | Componente existente |
| Upload TUS | Preservar/adaptar | Cliente e endpoint existentes |
| Operações de ficheiros | Preservar/adaptar | API existente |
| Preview | Preservar/adaptar | Vários visualizadores já existem |
| Editor | Preservar/adaptar | Ace existente |
| Partilhas | Preservar/adaptar | API e páginas existentes; QR Code não confirmado |
| Utilizadores/permissões | Preservar/adaptar | Modelo e páginas existentes |
| Recentes | Investigar/desenvolver | Não identificado como secção/endpoint dedicado |
| Favoritos | Investigar/desenvolver | Não identificado como funcionalidade dedicada |
| Lixeira | Investigar/desenvolver | Não identificada como funcionalidade dedicada |
| Plano/upgrade de armazenamento | Não implementar sem requisito | Mockup, não há billing identificado |
| Tema escuro | Investigar/adaptar | Existem temas/configuração; validar comportamento global |

## 12. Próximas tarefas para concluir a Fase 1

1. Executar build e testes do frontend e backend no ambiente de desenvolvimento.
2. Mapear detalhadamente cada componente Vue com os endpoints usados.
3. Documentar payloads e respostas das rotas principais.
4. Verificar a configuração de autenticação, armazenamento de tokens e expiração.
5. Validar permissões e regras no backend.
6. Fazer inventário de dependências e versões vulneráveis.
7. Criar matriz final de requisitos dos mockups: existente / adaptar / desenvolver / excluir.
8. Definir estratégia de segurança e manutenção do fork NUVORA.

## 13. Decisão recomendada

Prosseguir com a modernização do frontend Vue 3/TypeScript sobre a API existente apenas em ambiente de desenvolvimento e teste. Não publicar a NUVORA em produção até concluir a avaliação e mitigação dos riscos de segurança do backend arquivado.
