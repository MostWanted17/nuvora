# Resolução de problemas

Comece sempre pelos registos:

```bash
docker compose ps
docker compose logs --tail 100 nuvora
```

## Não encontro o código de configuração inicial

```bash
docker compose logs nuvora | grep -A1 "configuração inicial"
```

O código muda a cada arranque. Se não aparecer, já existe um utilizador: use o ecrã
de início de sessão. Se perdeu a palavra-passe, veja
[Recuperar o acesso de administrador](administracao.md#recuperar-o-acesso-de-administrador).

## "Código de configuração inválido"

Use o código do arranque **actual** (após um reinício há um código novo). Hífenes,
espaços e maiúsculas/minúsculas são ignorados.

## "Demasiadas tentativas falhadas" (erro 429)

O utilizador ou o IP estão temporariamente bloqueados após várias falhas. Aguarde
(no máximo 15 minutos por utilizador) ou reinicie o serviço
(`docker compose restart nuvora`) para limpar os contadores. Ver
[Limite de tentativas](administracao.md#limite-de-tentativas-de-login).

## Não consigo aceder a partir de outro computador

Por omissão a porta só escuta em `127.0.0.1`. Use o [proxy HTTPS](instalacao.md#https-com-o-proxy-incluído)
ou, numa rede de confiança, `NUVORA_BIND=0.0.0.0` no `app/.env`.

## O browser diz que o certificado não é de confiança

Está a usar o proxy com `NUVORA_DOMAIN=localhost` (certificado da CA local do
Caddy). Defina `NUVORA_DOMAIN` com um domínio público que aponte para o servidor.
Se o certificado não for emitido, veja `docker compose logs proxy`: normalmente o
DNS ainda não aponta para o servidor ou as portas 80/443 estão fechadas.

## A sessão termina a meio de um carregamento grande

As sessões duram 2 horas sem renovação. Aumente-as:

```bash
docker compose stop nuvora
docker compose run --rm --no-deps --entrypoint nuvora nuvora \
  config set --tokenExpirationTime 8h -d /database/nuvora.db
docker compose up -d
```

Formatos válidos: `30m`, `2h`, `2h30m`, `24h`.

## Carregamentos grandes falham atrás de um proxy

O proxy tem de aceitar corpos grandes: no Caddy incluído o limite é 10 GB
(`docker/caddy/Caddyfile`); no nginx use `client_max_body_size` e
`proxy_request_buffering off;`.

## "permission denied" ao carregar ou criar ficheiros

O contentor corre como o utilizador UID 1000. A pasta de dados no anfitrião tem de
permitir escrita a esse UID:

```bash
sudo chown -R 1000:1000 app/dados     # ou a pasta de NUVORA_DATA_DIR
```

## "database is locked" ao usar a linha de comandos

O serviço está a correr. Pare-o primeiro (`docker compose stop nuvora`), corra o
comando com `docker compose run ...` e volte a arrancar.

## Os ficheiros apagados não libertam espaço

Estão no Lixo durante 30 dias. Esvazie o Lixo para libertar o espaço já.

## Reportar um problema

Abra uma issue com a versão, como instalou, os passos para reproduzir e os registos
relevantes (sem palavras-passe, tokens nem nomes de ficheiros privados). Problemas
de segurança: [SECURITY.md](../../SECURITY.md).
