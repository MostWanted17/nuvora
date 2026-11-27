# NUVORA — Fase 6: Administração e configurações

## Objectivo
Modernizar visualmente as áreas administrativas existentes do File Browser, mantendo os componentes Vue, contratos da API, stores, validações, permissões e fluxos de gravação/remoção.

## Áreas abrangidas
- Navegação das configurações: Perfil, Gestão de partilhas, Configurações globais e Gestão de utilizadores.
- Perfil: preferências do utilizador, idioma, opções de navegação e alteração de palavra-passe.
- Utilizadores: listagem, criação, edição e remoção, conforme permissões existentes.
- Configurações globais: branding, directórios, regras, limites e opções existentes.
- Partilhas: listagem, cópia de links e remoção de partilhas existentes.

## Implementação incluída
- Nova folha `frontend/src/css/nuvora-admin.css`.
- Importação da folha no `frontend/src/css/styles.css`.
- Navegação de configurações com aparência de tabs/cartões.
- Cartões, formulários, tabelas, regras e acções administrativas modernizados.
- Adaptação responsiva para ecrãs pequenos.
- Ajustes de cores para tema escuro, mantendo o mecanismo de tema existente.

## Preservado deliberadamente
- Views `Settings.vue`, `Profile.vue`, `Users.vue`, `User.vue`, `Global.vue` e `Shares.vue`.
- APIs `users`, `settings` e `share`.
- Componentes `UserForm`, `Rules`, `Themes`, `Languages` e `AceEditorTheme`.
- Verificações `user.perm.admin` e `user.perm.share`.
- Fluxos de autenticação, palavra-passe, criação, edição, eliminação e confirmação.

## Limites
Esta entrega é uma modernização visual CSS. Não cria permissões novas, não altera papéis, não adiciona MFA, auditoria, quotas ou funcionalidades administrativas que não estejam presentes no backend. As opções globais existentes devem continuar a ser usadas conforme suportadas pela versão do servidor.

## Aplicação
Extrair o ZIP na raiz do repositório, preservando os caminhos. Fazer backup antes de substituir ficheiros.

## Validação
Na pasta `frontend`:

```bash
pnpm install --frozen-lockfile
pnpm run typecheck
pnpm run lint
pnpm run test
pnpm run build
```

Testes manuais recomendados:
1. Utilizador normal não vê opções administrativas sem permissão.
2. Administrador consegue listar, criar, editar e eliminar utilizadores.
3. Perfil permite guardar preferências e alterar palavra-passe conforme método de autenticação.
4. Configurações globais carregam e guardam os valores existentes.
5. Gestão de partilhas permite copiar e revogar links.
6. Tema claro/escuro e layout mobile mantêm legibilidade.
7. Verificar tabela em ecrãs estreitos com scroll horizontal quando necessário.

## Nota de qualidade
O ambiente desta execução não tem Node.js 24+ e pnpm 10+ instalados; por isso, o build, typecheck, lint e testes automatizados não foram executados aqui. A entrega deve ser considerada preparada para validação no ambiente do projecto, não certificada em produção.
