# NUVORA — teste de segurança interno e registo de riscos

Data: 2026-11-26. Versão testada: ramo `main` com configuração inicial, proxy
Caddy e Go 1.26.

> **Importante:** este é um teste interno feito pela equipa de desenvolvimento
> (com apoio de IA), não um teste de intrusão independente. Não substitui um
> pentest externo. A aceitação formal dos riscos residuais abaixo é uma decisão
> do responsável pelo sistema, não deste documento.

## 1. Âmbito e método

Ambiente limpo (`docker compose -p nuvora-teste --profile https up`), sem dados.
Testes manuais com browser e `curl` contra a aplicação (porta 8080) e o proxy
(HTTPS 8443), com um administrador e um utilizador comum (`bob`, âmbito `/bob`).
Análise estática de dependências: `govulncheck` (0 vulnerabilidades alcançáveis)
e `pnpm audit --prod`.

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
| 11 | Partilhar ficheiro fora do âmbito | Sem fuga |
| 12 | HTML carregado e aberto em linha (XSS armazenado) | Servido com `CSP: script-src 'none'` e `nosniff`; scripts não correm |
| 13 | Corpo de login com 2 MB | Recusado |
| 14 | HTTP → HTTPS, HSTS, cabeçalhos de segurança | 308 para HTTPS; HSTS, CSP, X-Frame-Options, nosniff, Referrer-Policy, COOP presentes |
| 15 | Contentor | UID 1000, raiz só de leitura, sem capabilities |

Correcção feita durante o teste: nenhuma de segurança. (Foi corrigido um defeito
visual no ecrã de configuração.)

## 3. Riscos residuais

| ID | Risco | Prob. | Impacto | Mitigação actual | Recomendação |
|----|-------|-------|---------|------------------|--------------|
| R1 | Força bruta no login: não há limite de tentativas na aplicação (6 tentativas em ~2 s) | Média | Alto | Mínimo de 12 caracteres | Limitar pedidos no proxy ou firewall (p. ex. fail2ban sobre os registos), ou VPN/SSO com MFA |
| R2 | Sem autenticação de dois factores | Média | Alto | Palavras-passe longas, sessões de 2 h revogáveis | MFA no proxy (SSO/IdP) se a NUVORA for acessível da Internet |
| R3 | O código de configuração inicial aparece nos registos | Baixa | Alto | Uso único, ~59 bits, só válido sem utilizadores | Concluir a configuração logo após instalar; restringir acesso aos registos |
| R4 | Ficheiros HTML de utilizadores abertos na mesma origem | Baixa | Médio | CSP `script-src 'none'` e `nosniff` | Aceitável; não desactivar a CSP |
| R5 | Token JWT guardado em `localStorage` (exposto se houver XSS) | Baixa | Alto | CSP restritiva, sessões curtas, revogação | Manter dependências actualizadas |
| R6 | Chave de assinatura na base de dados | Baixa | Alto | Volume protegido | Cifrar cópias de segurança; acesso restrito ao anfitrião |
| R7 | Certificado: em `localhost` o Caddy usa uma CA local não confiada pelos browsers | — | Baixo | — | Em produção definir `NUVORA_DOMAIN` com DNS público (Let's Encrypt automático) |
| R8 | Teste não independente | — | — | Este documento | Pentest externo antes de expor à Internet |

## 4. Decisão

| Risco | Decisão (aceitar / mitigar / transferir) | Responsável | Data |
|-------|------------------------------------------|-------------|------|
| R1–R8 | _por preencher_ | | |
