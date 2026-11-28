# Guia do utilizador

Este guia é para quem usa a NUVORA no dia-a-dia. Para instalar, veja
[Instalação](instalacao.md); para gerir utilizadores, [Administração](administracao.md).

- [Iniciar sessão](#iniciar-sessão)
- [A interface](#a-interface)
- [Carregar e criar](#carregar-e-criar)
- [Trabalhar com ficheiros](#trabalhar-com-ficheiros)
- [Pré-visualizar e editar](#pré-visualizar-e-editar)
- [Recentes, Com estrela e Acesso rápido](#recentes-com-estrela-e-acesso-rápido)
- [Lixo](#lixo)
- [Partilhar por ligação](#partilhar-por-ligação)
- [Pesquisar](#pesquisar)
- [Definições pessoais](#definições-pessoais)
- [Atalhos de teclado](#atalhos-de-teclado)
- [Perguntas frequentes](#perguntas-frequentes)

## Iniciar sessão

Abra o endereço da NUVORA que o administrador lhe deu e introduza o nome de
utilizador e a palavra-passe.

- Depois de **5 tentativas falhadas** seguidas a conta fica bloqueada durante
  pouco tempo (30 segundos, depois 1 minuto, 2 minutos... até 15 minutos). Aguarde
  e tente de novo; não é preciso contactar ninguém.
- A sessão termina sozinha após um período sem actividade (2 horas por omissão).
- **Terminar sessão** (menu lateral) invalida a sessão de imediato, também noutros
  separadores do mesmo browser.

## A interface

| Zona | O que tem |
|------|-----------|
| Barra lateral | **Carregar ficheiros**, **Nova pasta**, e as secções Os meus ficheiros, Recentes, Com estrela, Partilhados e Lixo. Em baixo, o espaço em disco e as Definições. |
| Topo | Pesquisa, mudança entre vista em lista e em grelha, e o menu de acções do item seleccionado. |
| Cabeçalho da página | Saudação, caminho actual (clique para subir de nível) e o número de pastas e ficheiros. |
| Lista | Nome, Modificado, Tamanho, Tipo e, para administradores, Proprietário. Clique no título de uma coluna para ordenar. |

No telemóvel, a barra lateral abre no botão ☰.

Só vê a sua pasta pessoal (o seu **âmbito**): o administrador decide qual é. Não
consegue ver nem alterar ficheiros fora dela.

## Carregar e criar

- **Carregar ficheiros:** botão na barra lateral, ou arraste ficheiros e pastas do
  computador para a janela. Os carregamentos grandes são enviados por partes; se a
  ligação cair, retomam onde ficaram.
- Se já existir um ficheiro com o mesmo nome, a NUVORA pergunta se quer
  substituir, guardar com outro nome ou saltar.
- **Nova pasta** e **Novo ficheiro** (ficheiro de texto vazio que abre no editor).

## Trabalhar com ficheiros

Seleccione um item com um clique (com Ctrl/Shift para vários) e use o menu de
acções ou o botão direito:

| Acção | Notas |
|-------|-------|
| Transferir | Vários itens ou pastas são transferidos como arquivo (ZIP, tar.gz...). |
| Renomear | Também com F2. |
| Mover / Copiar | Escolha a pasta de destino. |
| Eliminar | Vai para o **Lixo**; não é apagado de imediato. |
| Adicionar a / Remover de Com estrela | Marca o item como favorito. |
| Partilhar | Cria uma ligação pública. |
| Informações | Tamanho, datas, tipo e cálculo de checksums (MD5, SHA-1, SHA-256, SHA-512). |
| Permissões | Só administradores. Ler, escrever e executar para dono, grupo e outros (como o `chmod`); numa pasta, pode aplicar a tudo o que está dentro. |

As acções que aparecem dependem das permissões que o administrador lhe deu.

## Pré-visualizar e editar

Abra um ficheiro com duplo clique (ou um clique, se activar essa opção nas
Definições).

- **Pré-visualização:** imagens, vídeo e áudio (com legendas), PDF, ePub e
  Markdown. Use as setas para passar ao ficheiro seguinte ou anterior.
- **Editor:** ficheiros de texto e código abrem num editor com realce de sintaxe.
  Guarde com Ctrl+S ou no botão de guardar; se sair sem guardar, a NUVORA avisa.

## Recentes, Com estrela e Acesso rápido

- **Recentes:** os ficheiros modificados mais recentemente na sua pasta.
- **Com estrela:** os itens que marcou. As estrelas são pessoais, acompanham o item
  se o renomear ou mover, e voltam se restaurar o item do Lixo.
- **Acesso rápido:** na entrada de "Os meus ficheiros", cartões com as pastas onde
  trabalhou há menos tempo.

## Lixo

Eliminar um ficheiro ou pasta move-o para o **Lixo**. No Lixo pode:

- **Restaurar:** volta ao sítio original. Se lá já existir um item com o mesmo
  nome, o restaurado fica com " (restaurado)" no nome, para nada ser substituído.
- **Eliminar definitivamente** um item, ou **Esvaziar o Lixo**. Não há volta atrás.

Os itens com mais de **30 dias** no Lixo são apagados automaticamente.

Os ficheiros no Lixo continuam a ocupar espaço até serem apagados de vez.

## Partilhar por ligação

1. Seleccione um ficheiro ou pasta e escolha **Partilhar**.
2. Opcionalmente defina um **prazo** (a ligação deixa de funcionar depois) e uma
   **palavra-passe**.
3. Copie a ligação e envie-a. Quem a tiver pode ver e transferir o item sem conta
   na NUVORA. Numa pasta, vê só o que está dentro dela.

Em **Partilhados** vê as suas ligações activas e pode apagá-las; apagar uma ligação
corta o acesso de imediato.

> Trate uma ligação de partilha como uma chave: qualquer pessoa que a tenha entra.
> Use palavra-passe e prazo para conteúdo sensível.

## Pesquisar

Use a caixa de pesquisa no topo (ou Ctrl+Shift+F). A pesquisa procura pelo nome
dentro da pasta actual e das subpastas. Pode filtrar por tipo (imagens, vídeo,
áudio, PDF) com os botões que aparecem.

A pesquisa, os Recentes e o Acesso rápido usam um índice. O que faz na NUVORA
aparece de imediato; ficheiros copiados directamente para o disco do servidor
(fora da NUVORA) podem demorar alguns minutos a aparecer.

## Definições pessoais

Em **Definições → Perfil**:

- idioma da interface;
- ocultar ficheiros começados por ponto;
- abrir ficheiros e pastas com um só clique;
- ir para o destino depois de copiar ou mover;
- formato de data exacto;
- tema do editor;
- **mudar a palavra-passe** (pede a actual). Mudar a palavra-passe termina as
  sessões abertas noutros dispositivos.

O tema claro/escuro segue o do sistema, salvo se o administrador fixar um.

## Atalhos de teclado

| Tecla | Acção |
|-------|-------|
| Ctrl+A | Seleccionar tudo |
| Ctrl+C / Ctrl+X / Ctrl+V | Copiar / cortar / colar |
| Delete | Eliminar (para o Lixo) |
| F2 | Renomear |
| Esc | Limpar a selecção |
| Ctrl+Shift+F | Pesquisar |
| Ctrl+S | Guardar no editor |

No Mac, use ⌘ em vez de Ctrl.

## Perguntas frequentes

**Esqueci-me da palavra-passe.** Peça ao administrador que a mude em Definições →
Utilizadores.

**Aparece "Demasiadas tentativas falhadas".** Aguarde alguns minutos; o bloqueio
desaparece sozinho.

**Apaguei um ficheiro por engano.** Vá ao Lixo e restaure-o (até 30 dias).

**Um carregamento grande falhou.** Volte a carregá-lo: retoma onde parou. Se
falhar sempre, informe o administrador (pode haver um limite de tamanho no proxy).

**Não vejo um botão (eliminar, partilhar...).** A sua conta não tem essa
permissão; fale com o administrador.
