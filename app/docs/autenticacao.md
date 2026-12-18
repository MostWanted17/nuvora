# Métodos de autenticação

A NUVORA tem quatro métodos de autenticação. O método por omissão (**JSON**, nome e
palavra-passe guardados na NUVORA) serve a maioria dos casos.

Os comandos `nuvora config set` abaixo alteram a base de dados, por isso com Docker
correm com o serviço parado:

```bash
docker compose stop nuvora
docker compose run --rm --no-deps --entrypoint nuvora nuvora \
  config set --auth.method=json -d /database/nuvora.db
docker compose up -d
```

Nos exemplos seguintes abreviamos para `nuvora config set ...`.

## JSON (omissão)

Utilizadores e palavras-passe (bcrypt) ficam na base de dados da NUVORA. Inclui o
[limite de tentativas](administracao.md#limite-de-tentativas-de-login).

```bash
nuvora config set --auth.method=json
```

Pode juntar **reCAPTCHA** ao ecrã de início de sessão:

```bash
nuvora config set --auth.method=json \
  --recaptcha.key CHAVE-DO-SITE --recaptcha.secret CHAVE-PRIVADA
# outro fornecedor compatível:
nuvora config set --recaptcha.host https://recaptcha.net
```

O reCAPTCHA carrega código da Google no browser; a política de segurança (CSP) da
NUVORA pode ter de ser ajustada para o permitir.

### Verificação em dois passos

Cada utilizador activa a sua em **Definições → Perfil**: confirma a palavra-passe, lê
o código QR com uma aplicação de autenticação (TOTP: Google Authenticator, Proton
Pass, Aegis, etc.) e escreve o código de 6 dígitos. A partir daí o início de sessão
pede a palavra-passe e o código.

- Ao activar são mostrados, uma única vez, **10 códigos de recuperação**. Cada um
  serve para entrar uma vez se perder o telemóvel. Guarde-os fora do servidor.
- Activar termina as outras sessões desse utilizador.
- Cada código só é aceite uma vez, e os códigos errados contam para o limite de
  tentativas.
- Para desactivar são precisos a palavra-passe e um código.
- A hora do servidor e do telemóvel tem de estar certa (tolerância de 30 segundos).
- As contas com a palavra-passe bloqueada, se não forem de administrador, não a podem
  activar.

Quem perder o telemóvel **e** os códigos precisa de alguém com acesso ao servidor:

```bash
docker compose stop nuvora
docker compose run --rm --no-deps --entrypoint nuvora nuvora \
  users 2fa-reset NOME -d /database/nuvora.db
docker compose up -d
```

## Cabeçalho do proxy

Para usar o início de sessão de um proxy ou fornecedor de identidade (SSO, por
exemplo Authelia ou oauth2-proxy), o proxy envia o nome do utilizador num cabeçalho:

```bash
nuvora config set --auth.method=proxy --auth.header=X-Forwarded-User
```

> **Atenção:** a NUVORA confia cegamente nesse cabeçalho. Se for possível chegar à
> NUVORA sem passar pelo proxy, qualquer pessoa pode enviar o cabeçalho e entrar
> como qualquer utilizador, incluindo o administrador. Garanta que a porta da
> NUVORA não é acessível directamente e que o proxy substitui o cabeçalho vindo do
> cliente.

Com este método, a **autenticação de dois factores** é feita pelo fornecedor de
identidade: a NUVORA recebe só o utilizador e não pede o código dela.

## Hook (script externo)

A NUVORA entrega o nome e a palavra-passe a um programa seu, que decide se o
utilizador entra:

```bash
nuvora config set --auth.method=hook --auth.command="/usr/local/bin/nuvora-auth.sh"
```

O programa recebe `USERNAME` e `PASSWORD` como variáveis de ambiente e escreve linhas
`chave=valor`:

| Linha | Efeito |
|-------|--------|
| `hook.action=auth` | Aceita; cria ou actualiza o utilizador. |
| `hook.action=block` | Recusa o início de sessão. |
| `hook.action=pass` | Usa a validação interna da NUVORA. |

Com `auth` pode ainda definir o utilizador:

```
user.perm.admin=false
user.perm.create=true
user.perm.rename=true
user.perm.modify=true
user.perm.delete=true
user.perm.share=true
user.perm.download=true
user.scope=/equipa
user.locale=pt-pt
user.viewMode=list
user.singleClick=false
user.hideDotfiles=true
```

> **Atenção:** `USERNAME` e `PASSWORD` vêm de quem tenta entrar. A NUVORA executa o
> programa sem shell, mas o seu script deve tratá-los como dados não confiáveis:
> use sempre aspas (`"$USERNAME"`) e nunca os passe a `eval`, `sh -c` ou
> substituição de comandos, ou qualquer pedido de login passa a executar código no
> servidor.

Exemplo mínimo em shell (substitua a verificação pela sua):

```sh
#!/bin/sh
if [ "$USERNAME" = "ana" ] && verificar-no-ldap "$USERNAME" "$PASSWORD"; then
  echo "hook.action=auth"
  echo "user.scope=/ana"
else
  echo "hook.action=block"
fi
```

## Sem autenticação

```bash
nuvora config set --auth.method=noauth
```

Toda a gente que chegue à NUVORA entra como o utilizador com id 1 (normalmente o
administrador). Só faz sentido num computador pessoal sem rede ou atrás de um proxy
com a sua própria autenticação. **Nunca** com a NUVORA acessível a outras pessoas.
