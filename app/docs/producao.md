# NUVORA em produção

Este guia cobre os controlos de implantação da auditoria de segurança (Fase 8).
O `compose.yaml` incluído já traz os controlos do contentor; os restantes dependem
da sua infraestrutura.

## 1. Nunca expor a porta da aplicação directamente

Por omissão o `compose.yaml` publica a porta apenas em `127.0.0.1`. Coloque um
reverse proxy com HTTPS à frente. Exemplo com [Caddy](https://caddyserver.com)
(certificado TLS automático e HTTP redireccionado para HTTPS):

```caddyfile
ficheiros.exemplo.pt {
	encode zstd gzip
	request_body {
		max_size 10GB
	}
	header {
		Strict-Transport-Security "max-age=31536000; includeSubDomains"
	}
	reverse_proxy 127.0.0.1:8080
}
```

Com nginx, use `proxy_pass http://127.0.0.1:8080;`, `client_max_body_size`
adequado e `proxy_request_buffering off;` para uploads grandes.

Recomendado no proxy: limitação de pedidos (sobretudo em `/api/login`) e, se a
NUVORA não for pública, autenticação adicional (VPN, SSO/IdP com MFA ou lista de
IPs).

## 2. Contentor

Já configurado no `compose.yaml`:

- utilizador não-root (UID 1000);
- sistema de ficheiros só de leitura, com escrita apenas nos volumes e em `/tmp`;
- sem capabilities (`cap_drop: ALL`) e `no-new-privileges`;
- limite de processos.

## 3. Execução de comandos

O executor de comandos e os hooks estão **desligados por omissão**
(`disableExec=true`). Não os active em produção: têm problemas de segurança
conhecidos. Não configure hooks de autenticação nem comandos por utilizador.

## 4. Sessões

- Os tokens de sessão expiram ao fim de 2 horas (`tokenExpirationTime`).
- Terminar sessão revoga o token no servidor de imediato.
- Renovar um token invalida o anterior (após 30 segundos).
- Mudar a palavra-passe termina todas as sessões desse utilizador.
- A chave que assina os tokens fica na base de dados: proteja o volume
  `nuvora-database` e as cópias de segurança. A chave é gerada aleatoriamente na
  primeira execução; para terminar as sessões de alguém de imediato, mude-lhe a
  palavra-passe.

## 5. Utilizadores

- Contas individuais; nada de credenciais partilhadas.
- Dê a cada utilizador o âmbito (pasta) mínimo e só as permissões necessárias.
- Mantenha `followExternalSymlinks` desligado.
- Mude a palavra-passe do `admin` gerada no primeiro arranque.

## 6. Cópias de segurança

```sh
scripts/backup.sh /caminho/para/backups     # pára o serviço durante a cópia
scripts/restore.sh /caminho/nuvora-AAAAMMDD-HHMMSS.tar.gz
```

A cópia inclui a base de dados (utilizadores, partilhas, estrelas, Lixo), a
configuração e a pasta de ficheiros. Cifre-a antes de a guardar fora da máquina
(por exemplo `age` ou `gpg`), defina a retenção e **teste o restauro**
periodicamente.

## 7. Dependências

Verifique vulnerabilidades em cada versão:

```sh
go run golang.org/x/vuln/cmd/govulncheck@latest ./...
cd frontend && pnpm audit --prod
```

## Lista de verificação

- [ ] Reverse proxy com HTTPS; HTTP redireccionado; porta 8080 não exposta.
- [ ] Limitação de pedidos e, se aplicável, autenticação adicional no proxy.
- [ ] Executor de comandos e hooks desligados.
- [ ] Palavra-passe do `admin` alterada; contas individuais com âmbito mínimo.
- [ ] Cópias de segurança cifradas, com retenção definida e restauro testado.
- [ ] govulncheck e pnpm audit sem vulnerabilidades por resolver.
- [ ] Registos sem tokens nem palavras-passe; retenção e acesso definidos.
