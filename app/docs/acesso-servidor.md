# Acesso a todas as pastas do servidor

Por omissão a NUVORA só vê a pasta `./dados`. Com o ficheiro
`compose.servidor.yaml`, **os administradores** passam também a ver e alterar
todas as pastas do servidor, numa pasta chamada **`servidor`**. Os outros
utilizadores continuam limitados às suas pastas e nem vêem que ela existe.

## Ligar

No servidor, dentro da pasta `app/`:

```bash
docker compose -f compose.yaml -f compose.servidor.yaml up -d --build
```

Para não ter de repetir os `-f`, acrescente ao ficheiro `.env`:

```bash
COMPOSE_FILE=compose.yaml:compose.servidor.yaml
```

e passe a usar só `docker compose up -d --build`. Funciona também com o perfil
`https` (`docker compose --profile https up -d`).

Abra a NUVORA com uma conta de administrador: na raiz aparece a pasta
`servidor`, que é a raiz (`/`) do servidor. Por exemplo, `servidor/home` é
`/home` e `servidor/etc` é `/etc`.

## Desligar

Retire `compose.servidor.yaml` (ou a linha `COMPOSE_FILE`) e volte a correr
`docker compose up -d`.

## Como funciona

| | Sem `compose.servidor.yaml` | Com `compose.servidor.yaml` |
|---|---|---|
| Pastas visíveis | `./dados` | `./dados` + `/` do servidor em `/servidor` |
| Quem vê `/servidor` | — | Só administradores (leitura e escrita) |
| Utilizador do processo no contentor | UID 1000, sem capabilities | root, com `CHOWN`, `DAC_OVERRIDE`, `DAC_READ_SEARCH`, `FOWNER`, `FSETID` |

- O bloqueio de `/servidor` para quem não é administrador é feito no servidor
  (`--adminOnlyDir /servidor`), em todas as operações: listar, abrir,
  transferir, ZIP, carregar, apagar, mover, copiar, partilhar e pesquisar. Vale
  também para utilizadores cujo âmbito é `/`.
- **Lixo:** apagar em `/servidor` move o item para o Lixo da NUVORA (em
  `./dados`), como nas outras pastas. Como são discos diferentes, o item é
  copiado e só depois apagado: apagar pastas muito grandes demora e ocupa espaço
  em `./dados` durante 30 dias. Para libertar já o espaço, elimine-o
  definitivamente no Lixo.
- **Recentes e Acesso rápido** não incluem `/servidor` (o servidor inteiro tem
  milhões de ficheiros do sistema). A **pesquisa** dentro de `servidor/...`
  funciona, lendo o disco directamente (mais lenta); `proc`, `sys`, `dev` e
  `run` são ignoradas. A pesquisa a partir da raiz não entra em `servidor`.
- **Tamanho das pastas** em `/servidor`: calculado ao abrir a pasta, duas
  pastas de cada vez, até 20 segundos cada; o resultado é guardado durante 10
  minutos. Se o tempo acabar, aparece "> X" (pelo menos X).
- Ficheiros criados pela NUVORA neste modo ficam com dono **root** (também em
  `./dados`). Se mais tarde desligar o modo, a NUVORA (UID 1000) pode não os
  conseguir alterar; corrija com `sudo chown -R 1000:1000 dados`.

## Riscos — leia antes de ligar

Neste modo **um administrador da NUVORA controla o servidor inteiro**: pode ler
`/etc/shadow` e chaves privadas, alterar `/etc`, `~/.ssh/authorized_keys`,
serviços e programas. Quem roubar uma sessão de administrador fica, na prática,
com acesso root ao servidor.

Recomendações:

- poucos administradores; os restantes utilizadores sem a permissão de
  administrador;
- palavras-passe longas e únicas (o limite de tentativas de login já está
  activo);
- HTTPS obrigatório (perfil `https`) e, se possível, acesso só por VPN ou com
  autenticação extra no proxy (ver [produção](producao.md));
- manter a [execução de comandos](execucao-comandos.md) desligada;
- cuidado ao apagar ou mover pastas do sistema: a NUVORA não pede confirmação
  extra em `/servidor` e um erro pode deixar o servidor sem arrancar.
