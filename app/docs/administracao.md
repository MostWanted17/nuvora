# Administração

Para quem gere uma instalação da NUVORA: utilizadores, permissões, definições
globais e a linha de comandos.

- [Utilizadores](#utilizadores)
- [Âmbito (pasta do utilizador)](#âmbito-pasta-do-utilizador)
- [Permissões](#permissões)
- [Regras](#regras)
- [Registo de novos utilizadores](#registo-de-novos-utilizadores)
- [Sessões](#sessões)
- [Limite de tentativas de login](#limite-de-tentativas-de-login)
- [Definições globais](#definições-globais)
- [Linha de comandos](#linha-de-comandos)
- [Recuperar o acesso de administrador](#recuperar-o-acesso-de-administrador)
- [Registos](#registos)

## Utilizadores

Em **Definições → Utilizadores** pode criar, editar e apagar utilizadores. Cada
utilizador tem nome, palavra-passe (mínimo 12 caracteres, palavras-passe comuns
recusadas), idioma, âmbito, permissões e regras.

Boas práticas:

- uma conta por pessoa, nunca contas partilhadas;
- só dê permissão de administrador a quem precisa;
- impeça o utilizador de mudar a própria palavra-passe (`lockPassword`) só em
  contas de serviço.

Ao mudar a palavra-passe de alguém, todas as sessões dessa pessoa terminam de
imediato. Use isto para "expulsar" uma sessão suspeita.

## Âmbito (pasta do utilizador)

O **âmbito** é a pasta, relativa à pasta de dados, que o utilizador vê como raiz.
Um utilizador com âmbito `/ana` só vê `dados/ana`; não consegue sair dela (nem com
`..` nem com ligações simbólicas).

- `/` dá acesso a todos os ficheiros: reserve para administradores.
- A opção **Criar automaticamente a pasta do utilizador** (Definições globais)
  cria `/users/<nome>` para cada novo utilizador.
- Para pastas de equipa, dê a várias pessoas o mesmo âmbito (por exemplo
  `/equipa-financeira`).

O Lixo, as estrelas e os Recentes são calculados dentro do âmbito de cada um.
Administradores vêem a coluna **Proprietário**, que indica a que utilizador
pertence cada item.

## Permissões

| Permissão | Permite |
|-----------|---------|
| Administrador | Tudo, incluindo gerir utilizadores e definições globais. |
| Criar | Carregar ficheiros e criar pastas/ficheiros. |
| Renomear | Renomear e mover. |
| Modificar | Editar o conteúdo de ficheiros. |
| Eliminar | Enviar para o Lixo e esvaziá-lo. |
| Partilhar | Criar ligações públicas (requer Transferir). |
| Transferir | Descarregar ficheiros. |
| Executar | Usar a consola (só com a [execução de comandos](execucao-comandos.md) activa). |

Os valores para novos utilizadores definem-se em **Definições globais →
Predefinições de utilizador**.

## Regras

Regras escondem ou mostram caminhos, globalmente (Definições globais) ou por
utilizador. Os ficheiros bloqueados não aparecem nas listas, na pesquisa nem nas
partilhas, e não podem ser abertos.

- **Caminho:** `/privado` bloqueia essa pasta (relativo ao âmbito).
- **Expressão regular:** por exemplo `\.env$` bloqueia todos os ficheiros `.env`.
- Uma regra "permitir" num utilizador pode abrir uma excepção a uma regra global.

## Registo de novos utilizadores

Desligado por omissão. Se o ligar (**Permitir que utilizadores se registem**),
qualquer pessoa que chegue à NUVORA pode criar conta com as predefinições.

> Com o registo ligado, **active também "Criar automaticamente a pasta do
> utilizador"** ou defina um âmbito por omissão que não seja `/`. Caso contrário,
> cada conta nova vê, altera e apaga todos os ficheiros. A NUVORA escreve um aviso
> nos registos nesse caso.

## Sessões

- Duram 2 horas sem actividade (`tokenExpirationTime`, por exemplo `8h`); a
  interface renova-as enquanto está aberta.
- Terminar sessão invalida-a no servidor.
- Mudar a palavra-passe termina todas as sessões do utilizador.
- Apagar um utilizador invalida as suas sessões.

## Limite de tentativas de login

A NUVORA bloqueia temporariamente quem falha o início de sessão:

| Chave | Bloqueia depois de | Bloqueio |
|-------|--------------------|----------|
| Nome de utilizador | 5 falhas seguidas | 30 s, depois o dobro a cada falha, até 15 min |
| Endereço IP | 20 falhas | 1 min, depois o dobro, até 30 min |

Durante o bloqueio a resposta é `429` com `Retry-After`, mesmo com a palavra-passe
certa. Um início de sessão bem sucedido limpa o contador do utilizador. Os
contadores ficam em memória: reiniciar o serviço limpa-os.

O bloqueio por utilizador é curto de propósito, para que um atacante não consiga
impedir alguém de entrar durante muito tempo.

O IP vem do cabeçalho `X-Forwarded-For`/`X-Real-IP` quando existe. Atrás do proxy
Caddy incluído é fiável (o Caddy substitui o cabeçalho). Com a porta exposta
directamente, um atacante pode falsificá-lo e só o limite por utilizador conta.
Para mais protecção, veja [fail2ban](producao.md#fail2ban).

## Definições globais

Em **Definições → Definições globais** (só administradores):

- registo de utilizadores e criação automática de pastas;
- predefinições para novos utilizadores (âmbito, idioma, permissões, vista);
- regras globais;
- personalização: nome, tema, logótipo e CSS (ver [Personalização](personalizacao.md));
- carregamentos por partes (tamanho de cada parte e tentativas);
- comandos e hooks (só com a [execução de comandos](execucao-comandos.md) activa).

## Linha de comandos

O comando `nuvora` gere utilizadores, regras e configuração. Referência completa
em [`cli/`](cli/nuvora.md).

Com Docker, a base de dados fica bloqueada enquanto o serviço corre, por isso:

```bash
docker compose stop nuvora
docker compose run --rm --no-deps --entrypoint nuvora nuvora \
  users ls -d /database/nuvora.db
docker compose up -d
```

Exemplos (dentro do `run` acima):

```bash
users add ana 'palavra-passe-longa' --scope /ana --perm.share=false
users update ana --password 'nova-palavra-passe-longa'
users update ana --perm.admin
users rm ana
config cat                      # ver a configuração
config set --tokenExpirationTime 8h
```

## Recuperar o acesso de administrador

Se perder a palavra-passe do único administrador:

```bash
docker compose stop nuvora
docker compose run --rm --no-deps --entrypoint nuvora nuvora \
  users update admin --password 'nova-palavra-passe-longa' -d /database/nuvora.db
docker compose up -d
```

(Substitua `admin` pelo nome do administrador; `users ls` mostra-os.)

## Registos

```bash
docker compose logs -f nuvora
```

Mostram cada pedido com erro (`/api/login: 403 <IP>`), inícios de sessão falhados,
a configuração inicial e a purga do Lixo. Não contêm palavras-passe nem tokens.
Defina por quanto tempo guarda os registos e quem lhes acede (ver
[NUVORA em produção](producao.md)).
