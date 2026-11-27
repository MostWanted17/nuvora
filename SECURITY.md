# Política de segurança

## Reportar uma vulnerabilidade

**Não abra uma issue pública.** Use o aviso privado do GitHub: separador
**Security → Report a vulnerability** deste repositório.

Inclua, se possível: versão ou commit, passos para reproduzir, impacto e uma
proposta de correcção. Respondemos assim que possível e combinamos consigo a data
de divulgação depois de haver correcção.

## Versões suportadas

Só o ramo `main` recebe correcções. Não há versões antigas mantidas.

## Relação com o File Browser

A NUVORA deriva do [File Browser](https://github.com/filebrowser/filebrowser), que
deixou de receber correcções a 2026-09-01. As correcções de segurança da NUVORA são
feitas neste repositório; problemas que também afectem o File Browser não serão
corrigidos lá.

## O que já está protegido

- **Primeiro administrador** criado num ecrã de configuração inicial, com um código
  de uso único escrito nos registos do servidor; não há palavra-passe por omissão.
- **Sessões revogáveis:** terminar sessão invalida o token no servidor; mudar a
  palavra-passe termina todas as sessões desse utilizador; renovar o token invalida
  o anterior.
- **Limite de tentativas de login** por utilizador e por IP, com bloqueio
  progressivo (resposta 429).
- Palavras-passe com mínimo de 12 caracteres e lista de palavras-passe comuns
  recusadas; guardadas com bcrypt.
- Cabeçalhos de segurança (CSP, X-Frame-Options, nosniff, Referrer-Policy,
  Permissions-Policy, COOP); HTML de utilizadores servido com
  `script-src 'none'`.
- Utilizadores limitados à sua pasta (âmbito); symlinks para fora do âmbito
  recusados.
- **Execução de comandos e hooks desligados por omissão.**
- Contentor sem root, sistema de ficheiros só de leitura, sem capabilities.
- Proxy HTTPS opcional (Caddy) com HSTS.

## Riscos conhecidos

Estão descritos, com os resultados do último teste interno, em
[`app/docs/riscos.md`](app/docs/riscos.md). Os mais importantes:

- não há autenticação de dois factores (use SSO/VPN no proxy se a NUVORA for
  acessível da Internet);
- a **execução de comandos** tem problemas de segurança conhecidos herdados do
  projecto original: se a activar (`--disable-exec=false`), considere-a equivalente
  a dar acesso de shell ao servidor a quem tiver essa permissão;
- não houve ainda um teste de intrusão independente.

## Recomendações

Ver o guia [NUVORA em produção](app/docs/producao.md): HTTPS, limitação no proxy,
contas individuais, cópias de segurança cifradas e verificação de dependências.
