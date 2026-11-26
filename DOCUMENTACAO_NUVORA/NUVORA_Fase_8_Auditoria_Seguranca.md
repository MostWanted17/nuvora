# NUVORA — Fase 8: Auditoria de Segurança e Optimização

## Âmbito e base da análise

Análise estática inicial do código-fonte fornecido em `filebrowser-master.zip`. Esta entrega é um relatório de auditoria e plano de remediação; não representa um pentest, não altera o backend e não certifica a aplicação para produção.

## Resultado executivo

**Estado: NÃO APROVADO para exposição directa à Internet.** O README e SECURITY.md do próprio projecto indicam que o repositório foi arquivado em 2026-09-01, que não haverá novas correcções e que existem classes de problemas conhecidas sem resolução.

## Constatações confirmadas no código/documentação

### Crítico — Comando/Hook Runner

- `README.md` declara que o runner de comandos e hooks têm vulnerabilidades conhecidas e não serão corrigidos.
- `docs/command-execution.md` alerta que o hook runner e a shell interactiva estão desactivados por defeito desde v2.33.8.
- `cmd/root.go` define `disableExec` como `true` por defeito; `auth/hook.go`, `runner/runner.go` e `http/commands.go` executam processos através de `os/exec`.
- **Acção:** manter `FB_DISABLE_EXEC=true` (ou `--disable-exec=true`), não configurar hooks e não disponibilizar a shell interactiva. Não activar esta funcionalidade em produção.

### Alto — Sessões JWT não revogáveis

- `README.md` documenta que os JWT são auto-contidos e não podem ser revogados individualmente; tokens emitidos podem permanecer válidos até expirarem após logout ou alteração de palavra-passe, e refresh tokens podem ser reutilizados.
- `http/auth.go` valida JWT HS256 e a expiração, mas o mecanismo continua a ser stateless.
- **Acção:** colocar a aplicação atrás de reverse proxy com TLS e autenticação adicional confiável; limitar a exposição, usar expiração curta compatível com a operação e proteger rigorosamente a chave de assinatura. Uma correcção completa exige alterar o modelo de sessão no backend (identificadores de sessão server-side, rotação e revogação), com testes de regressão.

### Alto — Software sem manutenção de segurança

- `SECURITY.md` indica que nenhuma versão recebe correcções de segurança e que o repositório passou a read-only após 2026-09-01.
- **Acção:** tratar a NUVORA como fork que assume manutenção própria. Criar processo de monitorização de CVEs, actualização de dependências e revisão de alterações upstream. Avaliar substituição do núcleo se não for possível manter as correcções necessárias.

### Médio/Alto — Configuração de implantação

- O Dockerfile original cria utilizador não-root `user` (UID/GID 1000), o que é uma boa base.
- O `compose.yaml` de exemplo publica `8000:80` e usa Redis com credenciais de exemplo `default:filebrowser`, além de permissões Redis amplas (`+@all`). Não deve ser copiado para produção sem alterações.
- **Acção:** não publicar a porta da aplicação directamente na Internet; colocar reverse proxy na mesma rede privada; TLS obrigatório; segredos únicos e fora do repositório; Redis privado com ACL mínima e credenciais fortes, se Redis for realmente utilizado; volumes mínimos e permissões restritas; executar como não-root.

## Controlos obrigatórios antes de produção

- [ ] `FB_DISABLE_EXEC=true`; nenhum hook ou comando configurado.
- [ ] Reverse proxy com HTTPS/TLS moderno; HTTP redireccionado para HTTPS.
- [ ] Serviço da aplicação não exposto directamente à Internet.
- [ ] Autenticação adicional no proxy ou controlo de acesso de rede, conforme o modelo de utilização.
- [ ] Segredo JWT único, aleatório, protegido e com backup seguro.
- [ ] Contas administrativas individuais; sem partilha de credenciais; MFA no proxy/IdP se disponível.
- [ ] Utilizadores com scopes/directórios mínimos; validar isolamento entre utilizadores.
- [ ] `followExternalSymlinks=false` salvo necessidade formalmente justificada.
- [ ] Container sem privilégios, filesystem/rootfs read-only quando compatível, capabilities removidas e apenas volumes necessários montados.
- [ ] Redis não exposto, sem credenciais de exemplo e com ACL de menor privilégio.
- [ ] Backups cifrados e testados para base de dados, configuração e ficheiros; retenção definida.
- [ ] Logs sem tokens, passwords ou conteúdo de ficheiros; retenção e acesso definidos.
- [ ] Limites de tamanho, quota e rate limiting no proxy; testar uploads grandes e concorrentes.
- [ ] Headers de segurança definidos no proxy e validados sem quebrar preview/editor; CSP deve ser ajustada à aplicação real, não aplicada às cegas.
- [ ] Dependências Go e frontend inventariadas e verificadas por ferramentas de vulnerabilidade.
- [ ] Testes de autorização, path traversal, symlinks, upload malicioso, XSS, CSRF, partilhas e abuso de recursos concluídos.

## Plano de remediação recomendado

1. **Contenção de implantação:** desactivar runner/hooks, rede privada, TLS, proxy, container não-root, volumes mínimos e segredos fortes.
2. **Testes de autorização:** confirmar que utilizadores não acedem a ficheiros, shares, APIs ou directórios de outros utilizadores.
3. **Sessões:** desenhar e implementar sessões server-side revogáveis; rotação de refresh, logout efectivo e invalidação após mudança de credenciais.
4. **Ficheiros:** testar canonicalização de caminhos, symlinks, uploads, downloads, MIME/type detection, limites e concorrência.
5. **Web:** rever CSP, cookies, CORS, CSRF, XSS e headers no reverse proxy.
6. **Supply chain:** gerar SBOM, verificar CVEs, fixar versões e estabelecer rotina de actualização.
7. **Operação:** monitorização, alertas, backups restauráveis e plano de resposta a incidentes.

## Critérios de saída da Fase 8

A Fase 8 só deve ser considerada concluída após:

- correcções de backend revistas e testadas;
- testes automatizados e testes de segurança executados;
- configuração de produção revista;
- backup e restauro demonstrados;
- riscos residuais aceites formalmente.

**Importante:** um patch apenas de CSS/frontend não resolve os riscos de JWT, execução de comandos ou isolamento de dados. Não declarar a plataforma segura apenas porque o build passa.
