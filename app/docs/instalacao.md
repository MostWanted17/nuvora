# Instalação

A forma suportada de instalar a NUVORA é com **Docker Compose**. Não há imagens
publicadas num registo: a imagem é compilada na sua máquina a partir deste
repositório (demora alguns minutos na primeira vez).

- [Requisitos](#requisitos)
- [Instalar](#instalar)
- [Configuração inicial](#configuração-inicial)
- [Opções do compose](#opções-do-compose)
- [HTTPS com o proxy incluído](#https-com-o-proxy-incluído)
- [Actualizar](#actualizar)
- [Cópias de segurança](#cópias-de-segurança)
- [Desinstalar](#desinstalar)
- [Sem Docker](#sem-docker)

## Requisitos

- Linux, macOS ou Windows com [Docker](https://docs.docker.com/get-docker/) e
  Docker Compose v2 (`docker compose version`).
- 1 GB de RAM livre para compilar a imagem; depois a NUVORA usa muito pouco.
- Para HTTPS público: um domínio a apontar para o servidor e as portas 80 e 443
  abertas.

## Instalar

```bash
git clone https://github.com/MostWanted17/nuvora.git nuvora
cd nuvora/app
docker compose up -d --build
```

Verifique que está a correr:

```bash
docker compose ps          # estado "running (healthy)"
docker compose logs nuvora # registos, incluindo o código de configuração
```

## Configuração inicial

Enquanto não existir nenhum utilizador, a NUVORA não deixa iniciar sessão: mostra o
ecrã **Configuração inicial**, onde se cria o primeiro administrador.

1. Veja o código nos registos:

   ```bash
   docker compose logs nuvora
   ```

   Procure as linhas:

   ```
   NUVORA — configuração inicial
   Abra a NUVORA no browser e use este código: ABCD-EFGH-JKLM
   ```

2. Abra <http://localhost:8080>. É levado para o ecrã de configuração.
3. Introduza o código (maiúsculas, minúsculas e hífenes são indiferentes), o nome
   do administrador e uma palavra-passe com pelo menos 12 caracteres.
4. Clique **Criar administrador**. Fica com sessão iniciada.

O código:

- é gerado de novo a cada arranque enquanto não houver utilizadores;
- só serve uma vez e deixa de funcionar quando existe um administrador;
- prova que quem configura tem acesso ao servidor, para que um estranho que
  chegue primeiro à página não fique com a conta de administrador.

> Faça a configuração inicial logo depois de instalar, sobretudo se a NUVORA já
> estiver acessível a partir de outros computadores.

**Alternativa sem browser** (por exemplo para automatizar):

```bash
docker compose stop nuvora
docker compose run --rm --no-deps --entrypoint nuvora nuvora \
  users add admin 'uma-palavra-passe-longa' --perm.admin -d /database/nuvora.db
docker compose up -d
```

## Opções do compose

Defina-as num ficheiro `app/.env` (não é enviado para o git) ou na linha de
comandos, por exemplo `NUVORA_HTTP_PORT=9000 docker compose up -d`.

| Variável | Omissão | Para quê |
|----------|---------|----------|
| `NUVORA_DATA_DIR` | `./dados` | Pasta do anfitrião com os ficheiros geridos (montada em `/srv`). |
| `NUVORA_HTTP_PORT` | `8080` | Porta da NUVORA no anfitrião. |
| `NUVORA_BIND` | `127.0.0.1` | Endereço onde a porta escuta. Com `127.0.0.1` só este computador acede; use `0.0.0.0` para a rede local (sem HTTPS: só em redes de confiança). |
| `NUVORA_DOMAIN` | `localhost` | Domínio do proxy HTTPS. |
| `NUVORA_HTTP_PUBLIC_PORT` / `NUVORA_HTTPS_PORT` | `80` / `443` | Portas do proxy HTTPS. |
| `NUVORA_VERSION` | `dev` | Versão mostrada na aplicação. |

Exemplo de `app/.env`:

```ini
NUVORA_DATA_DIR=/srv/ficheiros
NUVORA_DOMAIN=ficheiros.exemplo.pt
```

Onde ficam os dados:

| O quê | Onde |
|-------|------|
| Ficheiros | `NUVORA_DATA_DIR` (por omissão `app/dados`) |
| Utilizadores, partilhas, estrelas, Lixo, definições | volume `nuvora_nuvora-database` |
| Configuração do servidor | volume `nuvora_nuvora-config` |
| Certificados do proxy | volume `nuvora_nuvora-caddy-data` |

O Lixo de cada utilizador é a pasta oculta `.nuvora-trash` dentro da sua pasta.

## Aceder a todas as pastas do servidor

Para que os administradores vejam e alterem todo o servidor (e não só
`./dados`), use também `compose.servidor.yaml`. Veja
[Acesso a todas as pastas do servidor](acesso-servidor.md), incluindo os riscos.

## HTTPS com o proxy incluído

```bash
NUVORA_DOMAIN=ficheiros.exemplo.pt docker compose --profile https up -d --build
```

- O [Caddy](https://caddyserver.com) obtém e renova o certificado Let's Encrypt
  sozinho e redirecciona HTTP para HTTPS, com HSTS.
- A porta 8080 continua só em `127.0.0.1`; o acesso externo passa pelo proxy.
- Sem `NUVORA_DOMAIN`, o Caddy usa `localhost` com um certificado da sua CA local:
  serve para testar, mas o browser avisa que não confia nele.
- Uploads até 10 GB por pedido; para mudar, edite `docker/caddy/Caddyfile`.

Se já tem um proxy (nginx, Traefik, outro Caddy), não use o perfil `https`: aponte o
seu proxy para `127.0.0.1:8080`. Ver [NUVORA em produção](producao.md).

## Actualizar

```bash
cd nuvora/app
scripts/backup.sh                 # recomendado antes de actualizar
git pull
docker compose up -d --build      # acrescente --profile https se o usar
```

Os dados ficam nos volumes e na pasta de dados; a actualização não lhes toca.
Leia o [CHANGELOG](../CHANGELOG.md) antes de actualizar.

## Cópias de segurança

```bash
scripts/backup.sh /caminho/para/backups
scripts/restore.sh /caminho/para/backups/nuvora-AAAAMMDD-HHMMSS.tar.gz
```

- A cópia inclui base de dados, configuração e pasta de ficheiros, num `.tar.gz`.
- O serviço pára durante a cópia (normalmente segundos) para a base de dados ficar
  consistente.
- **O restauro substitui tudo** o que existe actualmente.
- Os scripts precisam de `sh` (Linux, macOS, ou Git Bash/WSL em Windows).
- Cifre as cópias antes de as guardar fora da máquina e teste o restauro de vez em
  quando. Mais em [NUVORA em produção](producao.md#6-cópias-de-segurança).

## Desinstalar

```bash
docker compose --profile https down        # pára e remove os contentores
docker compose --profile https down -v     # ...e APAGA utilizadores e definições
```

A pasta de ficheiros (`NUVORA_DATA_DIR`) nunca é apagada pelo Docker.

## Sem Docker

Pode compilar um binário (ver [CONTRIBUTING.md](../../CONTRIBUTING.md#compilar)) e
corrê-lo directamente:

```bash
./nuvora -r /caminho/dos/ficheiros -a 127.0.0.1 -p 8080 -d /caminho/nuvora.db
```

A configuração inicial funciona da mesma forma: o código aparece na saída do
programa. Neste modo, o endurecimento do contentor e o proxy ficam a seu cargo.
