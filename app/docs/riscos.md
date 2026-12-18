# NUVORA — teste de segurança interno e registo de riscos

Datas: 2026-11-26 e 2026-11-27 (repetição após o limite de tentativas). Versão
testada: ramo `main` com configuração inicial, limite de tentativas de login, proxy
Caddy e Go 1.26.

> **Importante:** este é um teste interno feito pela equipa de desenvolvimento
> (com apoio de IA), não um teste de intrusão independente. Não substitui um
> pentest externo. A aceitação dos riscos residuais abaixo é uma decisão de
> quem opera cada instalação, não deste documento.

## 1. Âmbito e método

Ambiente limpo (`docker compose -p nuvora-teste --profile https up`), sem dados.
Testes manuais com browser e `curl` contra a aplicação (porta 8080) e o proxy
(HTTPS 8443), com um administrador e um utilizador comum (`bob`, âmbito `/bob`).
Análise de dependências: `govulncheck` (0 vulnerabilidades alcançáveis pelo
código) e `pnpm audit` (0 vulnerabilidades), a 2026-11-27.

## 2. Resultados

| # | Teste | Resultado |
|---|-------|-----------|
| 1 | Configuração inicial sem código / código errado | Recusado (403, atraso de 1 s) |
| 2 | Configuração inicial depois de existir administrador | 404; `required:false` |
| 3 | Palavra-passe curta no primeiro administrador | Recusada (mínimo 12) |
| 4 | API sem token / token forjado (`alg: none`) | 401 |
| 5 | Token depois de terminar sessão | 401 |
| 6 | Escrita só com cookie (sem `X-Auth`, tipo CSRF) | 401 |
| 7 | Utilizador comum: listar utilizadores, definições, ver o admin | 403 |
| 8 | Utilizador comum: promover-se a admin ou mudar o âmbito | 403 |
| 9 | Path traversal (`../`, `%2f`, `%2e%2e`, `....//`) em `/api/raw` e `/api/resources` | Sem fuga; redirecciona para a interface |
| 10 | Symlinks no âmbito a apontar para fora (ficheiro, `/etc/passwd`, pasta) | 403 |
| 11 | Utilizador comum cria partilha de ficheiro fora do âmbito (`/segredo.txt`, `..%2f`) | 404 / redireccionado; nenhuma partilha criada |
| 11b | Path traversal dentro de uma partilha pública (`/api/public/dl/<hash>/..%2f...`, `%2e%2e`, a seguir redireccionamentos) | 404; sem fuga |
| 12 | HTML carregado e aberto em linha (XSS armazenado) | Servido com `CSP: script-src 'none'` e `nosniff`; scripts não correm |
| 13 | Corpo de login com 2 MB | Recusado |
| 14 | HTTP → HTTPS, HSTS, cabeçalhos de segurança | 308 para HTTPS; HSTS, CSP, X-Frame-Options, nosniff, Referrer-Policy, COOP presentes |
| 15 | Contentor | UID 1000, raiz só de leitura, sem capabilities |
| 16 | Força bruta no login: 6 tentativas erradas seguidas | 5 × 403, depois 429 com `Retry-After: 30` |
| 17 | Palavra-passe certa durante o bloqueio, a partir de outro IP | 429 (o bloqueio por utilizador não se contorna mudando de IP) |
| 18 | Outro utilizador durante o bloqueio | Não afectado (200) |
| 19 | Ecrã de configuração inicial em telemóvel e tema claro | Correcto |

Correcções feitas a partir destes testes: limite de tentativas de login (R1);
defeitos visuais no ecrã de configuração.

## 3. Riscos residuais

| ID | Risco | Prob. | Impacto | Mitigação actual | Recomendação |
|----|-------|-------|---------|------------------|--------------|
| R1 | Força bruta no login | Baixa | Alto | **Mitigado:** bloqueio progressivo por utilizador (5 falhas) e por IP (20 falhas); mínimo de 12 caracteres e palavras-passe comuns recusadas | fail2ban para bloqueio persistente de IPs |
| R1b | Um atacante pode bloquear temporariamente a conta de alguém falhando de propósito | Média | Baixo | Bloqueio por utilizador limitado a 15 min | Aceitável; SSO/VPN à frente se for um problema |
| R1c | Com a porta exposta sem proxy, o IP vem de `X-Forwarded-For` e pode ser falsificado, anulando o limite por IP | Média | Baixo | O limite por utilizador mantém-se | Usar sempre o proxy (o Caddy incluído substitui o cabeçalho) |
| R2 | A verificação em dois passos é opcional: uma conta sem ela depende só da palavra-passe | Média | Alto | TOTP com códigos de recuperação, por utilizador; palavras-passe longas, sessões de 2 h revogáveis | Activar em todas as contas de administrador |
| R3 | O código de configuração inicial aparece nos registos | Baixa | Alto | Uso único, ~59 bits, só válido sem utilizadores | Concluir a configuração logo após instalar; restringir acesso aos registos |
| R4 | Ficheiros HTML de utilizadores abertos na mesma origem | Baixa | Médio | CSP `script-src 'none'` e `nosniff` | Aceitável; não desactivar a CSP |
| R5 | Token JWT guardado em `localStorage` (exposto se houver XSS) | Baixa | Alto | CSP restritiva, sessões curtas, revogação | Manter dependências actualizadas |
| R6 | Chave de assinatura na base de dados | Baixa | Alto | Volume protegido | Cifrar cópias de segurança; acesso restrito ao anfitrião |
| R7 | Certificado: em `localhost` o Caddy usa uma CA local não confiada pelos browsers | — | Baixo | — | Em produção definir `NUVORA_DOMAIN` com DNS público (Let's Encrypt automático) |
| R9 | Com `compose.servidor.yaml`, uma conta de administrador comprometida dá controlo total do servidor (root) | Baixa | Crítico | Desligado por omissão; só administradores vêem `/servidor`; limite de tentativas de login | Poucos administradores, HTTPS, VPN ou MFA no proxy; ver `docs/acesso-servidor.md` |
| R8 | Teste não independente | — | — | Este documento | Pentest externo antes de expor à Internet |

## 4. Decisão

Cada instalação deve registar a sua decisão sobre cada risco. Copie esta tabela
para a sua documentação interna:

| Risco | Decisão (aceitar / mitigar / transferir) | Responsável | Data |
|-------|------------------------------------------|-------------|------|
| R1–R9 | | | |
