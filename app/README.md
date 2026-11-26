<p align="center">
  <img src="./branding/banner.svg" width="480" alt="NUVORA"/>
</p>

**NUVORA** é uma plataforma de gestão de ficheiros na nuvem, instalada no seu próprio servidor. Aponte-a para uma pasta e acede aos ficheiros por uma interface web moderna: carregar, transferir, pré-visualizar, editar, partilhar por ligação e gerir utilizadores e permissões.

## Arranque rápido (Docker)

Só é preciso ter o [Docker](https://docs.docker.com/get-docker/) instalado.

```bash
docker compose up -d --build
docker compose logs nuvora   # mostra a palavra-passe inicial do utilizador "admin"
```

Abra <http://localhost:8080>. No primeiro arranque aparece o ecrã **Configuração inicial**: introduza o código mostrado nos registos (`docker compose logs nuvora`) e crie o administrador. O código só serve uma vez.

Com HTTPS (proxy Caddy incluído): `NUVORA_DOMAIN=ficheiros.exemplo.pt docker compose --profile https up -d`. Ver [docs/producao.md](docs/producao.md).

- Os ficheiros geridos ficam na pasta `./dados` (montada em `/srv` no contentor).
- A base de dados e a configuração ficam nos volumes `nuvora-database` e `nuvora-config`.
- Para mudar a porta: `NUVORA_HTTP_PORT=9000 docker compose up -d`.

Para parar: `docker compose down` (os dados mantêm-se).

## Segurança

Leia [SECURITY.md](SECURITY.md) antes de colocar o NUVORA em produção. Em resumo:

- **Não exponha o serviço directamente à Internet.** Coloque-o atrás de um proxy reverso com TLS.
- **Mantenha a execução de comandos desactivada** (é o valor por omissão). Ver [`docs/command-execution.md`](docs/command-execution.md).
- **As sessões são JWT sem revogação:** terminar sessão ou mudar a palavra-passe não invalida tokens já emitidos até expirarem.

## Documentação

- Instalação, configuração e implementação: [`docs`](docs)
- Linha de comandos: [`docs/cli/nuvora.md`](docs/cli/nuvora.md)
- Compilar e desenvolver: [CONTRIBUTING.md](CONTRIBUTING.md)

## Licença

[Apache License 2.0](LICENSE). O NUVORA é um trabalho derivado de software open source; ver [NOTICE](NOTICE).
