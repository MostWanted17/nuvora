<p align="center">
  <img src="app/branding/banner.svg" width="480" alt="NUVORA"/>
</p>

<p align="center">
  <b>Os seus ficheiros, no seu servidor, com uma interface moderna.</b><br/>
  Plataforma de gestão de ficheiros auto-alojada, em português.
</p>

---

A **NUVORA** transforma uma pasta do seu servidor numa "nuvem" privada acessível
pelo browser: carregar e transferir ficheiros, pré-visualizar e editar, partilhar
por ligação, marcar favoritos, recuperar do Lixo e gerir utilizadores com
permissões e pastas próprias. Corre num único contentor Docker, sem base de dados
externa.

![Os meus ficheiros](app/docs/static/ficheiros.jpg)

## Funcionalidades

- **Ficheiros:** carregar (incluindo pastas e ficheiros grandes, com retoma),
  transferir (ficheiros ou ZIP), criar, mover, copiar, renomear, pesquisar.
- **Pré-visualização e edição:** imagens, vídeo, áudio, PDF, ePub, Markdown e
  editor de texto/código.
- **Recentes, Com estrela e Acesso rápido** às pastas mais usadas.
- **Lixo:** o que se elimina pode ser restaurado durante 30 dias.
- **Partilhas** por ligação, com palavra-passe e prazo opcionais.
- **Utilizadores** com pasta própria (âmbito), permissões e regras de acesso.
- **Segurança:** configuração inicial protegida, sessões revogáveis, limite de
  tentativas de login, proxy HTTPS incluído. Ver [SECURITY.md](SECURITY.md).
- Interface em **português de Portugal**, tema claro/escuro, adaptada a telemóvel.

## Arranque rápido

Precisa apenas do [Docker](https://docs.docker.com/get-docker/) (com Docker Compose).

```bash
git clone https://github.com/MostWanted17/nuvora.git nuvora
cd nuvora/app
docker compose up -d --build
docker compose logs nuvora        # mostra o código de configuração inicial
```

1. Abra <http://localhost:8080>.
2. No ecrã **Configuração inicial**, introduza o código que aparece nos registos
   (formato `XXXX-XXXX-XXXX`), escolha o nome e a palavra-passe do administrador.
3. Pronto: os ficheiros que colocar em `app/dados` aparecem em "Os meus ficheiros".

O código só serve uma vez e deixa de existir assim que há um administrador.

### Com HTTPS

O `compose.yaml` inclui um proxy [Caddy](https://caddyserver.com) opcional que
obtém o certificado automaticamente:

```bash
NUVORA_DOMAIN=ficheiros.exemplo.pt docker compose --profile https up -d
```

O domínio tem de apontar para o servidor e as portas 80 e 443 têm de estar
abertas. Detalhes em [Instalação](app/docs/instalacao.md).

## Documentação

| Para quem | Documento |
|-----------|-----------|
| Quem instala | [Instalação](app/docs/instalacao.md) · [Actualizar e cópias de segurança](app/docs/instalacao.md#actualizar) |
| Quem usa | [Guia do utilizador](app/docs/guia-utilizador.md) |
| Quem administra | [Administração](app/docs/administracao.md) · [NUVORA em produção](app/docs/producao.md) · [Resolução de problemas](app/docs/resolucao-problemas.md) |
| Segurança | [SECURITY.md](SECURITY.md) · [Teste interno e riscos](app/docs/riscos.md) |
| Quem desenvolve | [CONTRIBUTING.md](CONTRIBUTING.md) · [Linha de comandos](app/docs/cli/nuvora.md) · [CHANGELOG](app/CHANGELOG.md) |

Índice completo: [`app/docs`](app/docs/README.md).

## Origem: File Browser

A NUVORA **não foi escrita do zero.** É um trabalho derivado do
[File Browser](https://github.com/filebrowser/filebrowser) (licença Apache 2.0),
um gestor de ficheiros open source em Go e Vue. O File Browser foi arquivado a
2026-09-01 e deixou de receber correcções; a NUVORA continua a partir dele.

**O que reaproveitamos do File Browser**

- o servidor em Go: API HTTP, sistema de ficheiros, utilizadores, permissões,
  regras, partilhas, pesquisa, carregamentos com retoma (tus), miniaturas;
- a base de dados embutida (BoltDB) e a linha de comandos (agora `nuvora`);
- a base da interface Vue: pré-visualizadores, editor, diálogos e traduções.

**O que é novo na NUVORA**

- nova interface e identidade visual (design system NUVORA), em português de
  Portugal, com formatos europeus e adaptação a telemóvel;
- Recentes, Com estrela, Lixo com purga automática, Acesso rápido e coluna
  Proprietário;
- ecrã de configuração inicial do administrador (sem palavra-passe por omissão);
- sessões revogáveis, limite de tentativas de login, cabeçalhos de segurança,
  contentor endurecido e proxy HTTPS;
- documentação, testes e scripts de cópia de segurança.

A NUVORA não é afiliada nem apoiada pelos autores do File Browser. O aviso de
direitos de autor do projecto original e a lista de alterações estão em
[NOTICE](NOTICE); o histórico das fases de desenvolvimento está em
[`app/docs/historico`](app/docs/historico).

## Contribuir

Issues e pull requests são bem-vindos. Leia o [CONTRIBUTING.md](CONTRIBUTING.md) e
o [Código de Conduta](CODE_OF_CONDUCT.md). Problemas de segurança: siga o
[SECURITY.md](SECURITY.md), nunca numa issue pública.

## Licença

[Apache License 2.0](LICENSE). Copyright © 2026 NUVORA. Partes do código:
Copyright © 2018 File Browser Contributors (ver [NOTICE](NOTICE)).
