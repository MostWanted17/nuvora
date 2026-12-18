# Registo de alterações

## NUVORA 1.0.0 (por lançar)

Primeira versão com a marca NUVORA, derivada do projecto open source descrito em [NOTICE](../NOTICE).

### Instalação e segurança

- **Configuração inicial**: sem utilizadores, a NUVORA mostra um ecrã para criar o primeiro administrador, protegido por um código de uso único escrito nos registos. Deixa de ser criada uma palavra-passe aleatória para `admin`.
- Proxy HTTPS opcional (Caddy) no `compose.yaml`, perfil `https`, com HSTS e redireccionamento HTTP → HTTPS.
- Compilação com Go 1.26.
- Teste de segurança interno e registo de riscos em `docs/riscos.md`.
- **Limite de tentativas de login:** bloqueio progressivo por utilizador (5 falhas) e por IP (20 falhas), resposta 429 e mensagem na interface.
- **Verificação em dois passos** (TOTP) opcional por utilizador, com códigos de recuperação de uso único. `nuvora users 2fa-reset` desactiva-a a quem perdeu o acesso. Ver `docs/autenticacao.md`.
- `NUVORA_DATA_DIR` para escolher a pasta de ficheiros no `compose.yaml`; os scripts de cópia de segurança respeitam-na.

### Acesso ao servidor

- `compose.servidor.yaml` (opcional): os administradores vêem e alteram todas as pastas do servidor em `/servidor`; os outros utilizadores não lhe têm acesso (`--adminOnlyDir`). Ver `docs/acesso-servidor.md`.
- Apagar para o Lixo e restaurar funcionam entre discos diferentes (copia e apaga quando não é possível mover).
- **Permissões** (só administradores): mudar leitura, escrita e execução de ficheiros e pastas, como o `chmod`, também para tudo o que está dentro de uma pasta (`POST /api/chmod/...`).

### Desempenho

- Editor empacota só os modos de linguagem mais usados (sem CDN): imagem Docker de 101 para 53 MB.
- Respostas JSON da API comprimidas com gzip; CSS/SVG/JSON pré-comprimidos; assets com hash em cache `immutable` de um ano.
- Listagens só lêem o conteúdo dos ficheiros quando a extensão não decide o tipo (≈1,7× mais pedidos por segundo).
- Removido o build "legacy" para browsers antigos.
- As listagens deixaram de procurar legendas para cada vídeo; procuram-nas só ao abrir o vídeo.
- Miniaturas limitadas também por memória (`--imageMemory`, 512 MB por omissão) e canceladas quando o browser desiste do pedido.
- Só pt-PT e inglês no pacote inicial; as outras línguas carregam-se quando escolhidas (login: 453 → 295 KB).
- Recentes, Acesso rápido e pesquisa usam um índice de ficheiros em memória, actualizado a cada alteração feita na NUVORA e reconstruído em segundo plano a cada 5 minutos de uso (≈13× mais pedidos por segundo com 25 000 ficheiros).
- Relatório em `docs/desempenho.md`.

### Línguas

- Os textos próprios da NUVORA (barra lateral, Acesso rápido, Recentes, Com estrela, Lixo, configuração inicial, login) passam a vir das traduções: pt-PT, inglês e pt-BR; as outras línguas usam o inglês nesses textos.
- Datas, tamanhos e tipos de ficheiro seguem a língua do utilizador (pt-PT mantém "24 nov 2026" e a vírgula decimal).

### Documentação e repositório

- Documentação reescrita em português: guia do utilizador, instalação, administração, autenticação, personalização, execução de comandos, resolução de problemas.
- README explica a origem no File Browser: o que foi reaproveitado e o que é novo.
- `LICENSE`, `NOTICE`, `SECURITY.md`, `CONTRIBUTING.md` e `CODE_OF_CONDUCT.md` na raiz do repositório; CI em `.github/workflows/ci.yaml` (frontend, backend, govulncheck, pnpm audit, imagem Docker).
- Removida a infra-estrutura de publicação herdada (GoReleaser, imagem s6, Homebrew, imagens Docker Hub de terceiros) e instruções de instalação que apontavam para pacotes inexistentes.
- Relatórios das fases de desenvolvimento movidos para `docs/historico`.

### Interface

- A coluna Tamanho mostra o tamanho total de cada pasta (calculado a partir do índice de ficheiros, sem ler o disco); em `/servidor` é calculado no servidor depois de a lista abrir (até 20 s por pasta, guardado 10 minutos; "> X" quando o tempo acaba).
- Pesquisa do cabeçalho: uma só caixa, centrada; os resultados abrem por baixo e a página já não salta ao abrir.
- Novo design segundo o design system NUVORA: barra lateral em altura total com acções "Carregar ficheiros" e "Nova pasta", cabeçalho de página com saudação, caminho e contagem de itens, tabela de ficheiros em cartão com colunas Nome, Modificado, Tamanho e Tipo, e ícones coloridos por tipo de ficheiro.
- Tipos de letra Mulish, Radio Canada Big e Red Hat Mono servidos localmente; ícones Lucide.
- Formatos europeus: `2,4 MB`, `Hoje, 14:32`, `24 nov 2026`.
- Novo ecrã de início de sessão, logótipo e ícones da aplicação.
- Tema escuro corrigido no editor de texto e na lista de ficheiros.

### Biblioteca

- **Recentes**: ficheiros modificados mais recentemente (até 200; pesquisa limitada a 20 000 entradas por pedido).
- **Com estrela**: marcar ficheiros e pastas por utilizador, guardado na base de dados; a estrela acompanha renomeações, sai quando o item vai para o Lixo e volta quando é restaurado (também para as estrelas no interior de uma pasta). Na lista de ficheiros, a acção alterna entre "Adicionar a" e "Remover de" Com estrela.
- **Lixo**: eliminar move o item para `/.nuvora-trash` dentro do âmbito do utilizador; restaurar (sem sobrescrever: acrescenta " (restaurado)"), eliminar definitivamente ou esvaziar. Itens com mais de 30 dias são purgados automaticamente pelo servidor (no arranque e de hora a hora, para todos os utilizadores). A pasta do Lixo está bloqueada para listagem, pesquisa, transferência, cópia, upload e partilha.
- **Acesso rápido**: na raiz de "Os meus ficheiros", cartões com as pastas que têm ficheiros modificados mais recentemente (número de ficheiros e tamanho).
- **Coluna Proprietário**: mostra "Eu" ou o utilizador cujo âmbito contém o item (visível para administradores; os restantes utilizadores só vêem os seus ficheiros).
- Nova API: `GET /api/quick-access`, `GET /api/recent`, `GET|POST|DELETE /api/starred/...`, `GET|DELETE /api/trash`, `POST /api/trash/{id}/restore`, `DELETE /api/trash/{id}`.

### Marca

- Nome NUVORA em toda a interface, títulos, manifesto e documentação.
- Comando `nuvora`, base de dados `nuvora.db`, variáveis de ambiente `NUVORA_*`, ficheiro de configuração `.nuvora.{json,toml,yaml}` e pasta `/etc/nuvora/`.
- Idioma por omissão: português (Portugal).

### Segurança

- Sessões revogáveis no servidor: terminar sessão invalida o token de imediato; renovar invalida o token anterior (após 30 s); mudar a palavra-passe termina todas as sessões do utilizador. Tokens de contas apagadas devolvem 401.
- Cabeçalhos de segurança em todas as respostas: CSP com `frame-ancestors`, `object-src` e `base-uri`, `X-Frame-Options`, `X-Content-Type-Options`, `Referrer-Policy`, `Permissions-Policy`.
- `compose.yaml` endurecido: porta só em `127.0.0.1` por omissão, sistema de ficheiros só de leitura, sem capabilities, `no-new-privileges`, limite de processos.
- Dependências actualizadas: frontend sem vulnerabilidades conhecidas (`pnpm audit`); backend sem vulnerabilidades alcançáveis (`govulncheck`).
- Novos `scripts/backup.sh` e `scripts/restore.sh` e guia [docs/producao.md](docs/producao.md).

### Servidor

- Não é possível criar partilhas de caminhos bloqueados pelas regras do utilizador, incluindo o Lixo.

- Uploads TUS: um bloco maior do que o tamanho declarado é rejeitado com 413 e revertido também em Windows (antes falhava com 500 e deixava os bytes a mais no ficheiro).

### Docker

- `Dockerfile` compila frontend e servidor dentro do Docker; `docker compose up -d --build` é suficiente para arrancar.

### Alterações incompatíveis

- A porta publicada pelo `compose.yaml` passa a escutar só em `127.0.0.1`; para aceitar ligações da rede defina `NUVORA_BIND=0.0.0.0` (de preferência atrás de um reverse proxy).

- `DELETE /api/resources/...` deixou de apagar definitivamente: o item vai para o Lixo. O espaço em disco só é libertado ao esvaziar o Lixo ou após 30 dias.

- As variáveis `FB_*` passam a `NUVORA_*`, o comando `filebrowser` passa a `nuvora` e a base de dados por omissão passa a `nuvora.db`.
- Tokens de sessão emitidos antes da mudança deixam de ser aceites (o emissor JWT mudou).
