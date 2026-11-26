# Política de segurança

## Responsabilidade

O NUVORA é mantido pela equipa NUVORA. O projecto open source em que se baseia deixou de receber correcções de segurança a 2026-09-01, por isso **todas as correcções passam a ser responsabilidade desta equipa**. A auditoria da Fase 8 (`DOCUMENTACAO_NUVORA/NUVORA_Fase_8_Auditoria_Seguranca.md`) lista os riscos conhecidos e o que falta remediar.

## Problemas conhecidos

- **Execução de comandos, runner e hooks.** Tem várias vulnerabilidades conhecidas. Está desactivada por omissão; se a activar (`--disable-exec=false`), considere-a equivalente a dar acesso de shell ao servidor.
- **Sessões e JWT.** As sessões são JWT auto-contidos e não podem ser revogadas: terminar sessão, mudar a palavra-passe ou renovar o token não invalida tokens emitidos antes, até expirarem. Assuma que um token divulgado é válido até ao fim do prazo.

## Recomendações de implementação

- Não expor directamente à Internet: usar um proxy reverso com TLS e, idealmente, autenticação própria.
- Manter a execução de comandos desactivada.
- Correr sem privilégios, dentro de um contentor (a imagem Docker oficial já usa um utilizador sem privilégios), montando apenas a pasta a servir.

## Reportar uma vulnerabilidade

Reporte de forma privada à equipa NUVORA, incluindo sempre que possível:

- a versão ou commit afectado;
- uma prova de conceito em texto (sem binários);
- os passos para reproduzir;
- a correcção recomendada, se a tiver.
