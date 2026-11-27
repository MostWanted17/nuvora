# Execução de comandos

> **Desligada por omissão, e deve continuar assim.** O executor de hooks e a consola
> interactiva vêm do projecto original e têm problemas de segurança conhecidos,
> que levaram a desligá-los por omissão. Activá-los equivale a dar a quem tiver a
> permissão "executar" acesso de shell ao servidor (dentro do contentor).

Só considere activar numa instalação pessoal, sem outros utilizadores, sabendo o
que está a fazer.

## Activar

Com Docker, acrescente ao serviço `nuvora` no `compose.yaml`:

```yaml
    environment:
      - NUVORA_DISABLE_EXEC=false
```

Sem Docker: `nuvora --disable-exec=false`.

## Hooks

Executam um comando antes ou depois de um evento: copiar, renomear, carregar,
eliminar e guardar (`before_copy`, `after_upload`, ...). O comando recebe:

| Variável | Conteúdo |
|----------|----------|
| `FILE` | caminho absoluto do ficheiro |
| `SCOPE` | pasta do utilizador |
| `TRIGGER` | nome do evento |
| `USERNAME` | utilizador |
| `DESTINATION` | destino (só copiar e renomear) |

```bash
nuvora cmds add after_upload "echo $FILE"
nuvora cmds ls
nuvora cmds rm after_upload 0
```

Também em **Definições → Definições globais**.

## Consola interactiva

Com a execução activa, o ícone `< >` no topo abre uma consola. Só os comandos
autorizados correm: por utilizador (Definições → Utilizadores → editar →
Comandos) ou para novos utilizadores (Definições globais). A consola usa
WebSockets: o proxy tem de os permitir (o Caddy incluído permite).

A imagem Docker é mínima (Alpine). Para ter outros programas, crie uma imagem
própria a partir da NUVORA:

```dockerfile
FROM nuvora:local
USER root
RUN apk add --no-cache p7zip
USER user
```
