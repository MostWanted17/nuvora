# Desempenho: NUVORA vs File Browser original

Data: 2026-11-27. Comparação da NUVORA (commit `e22fe37`) com o File Browser
original (`filebrowser-master`, a versão de que a NUVORA deriva), seguida de
propostas de melhoria.

## Método

- Os dois compilados da mesma forma (Node 24 + Go 1.26, `-trimpath -s -w`), cada
  um no seu contentor Docker, sem limites de recursos, na mesma máquina (Docker
  Desktop, VM Linux com 2 GB).
- **Mesmos dados** num volume Docker partilhado: 25 061 ficheiros (443 MB),
  uma árvore de 20 000 ficheiros, uma pasta com 5 000 ficheiros, um ficheiro de
  256 MB e 60 fotografias (1,2–1,8 MB).
- Mesma configuração (`config init` por omissão) e mesmo utilizador administrador.
- Carga com [`hey`](https://github.com/rakyll/hey) a partir de outro contentor
  na mesma rede. **Antes de cada teste o contentor é reiniciado**; o pico de RAM e
  a CPU consumida são lidos do cgroup (`memory.peak`, `cpu.stat`).
- O pico de RAM do cgroup inclui a cache de páginas do kernel: nos testes de
  transferência e carregamento reflecte sobretudo os ficheiros em cache, não a
  memória do processo.
- Frontend medido no browser (Performance API), com a cache vazia.

## Resultados

### Recursos base

| | File Browser | NUVORA |
|---|---:|---:|
| Imagem Docker | 55,8 MB | **101 MB** |
| Binário | 36,5 MB | **66,5 MB** |
| Frontend compilado (`dist`) | 11,6 MB, 240 ficheiros | **47,8 MB, 3 234 ficheiros** |
| Arranque até `/health` responder | 339 ms | 327 ms |
| RAM em repouso | 13,1 MB | 12,5 MB |
| CPU em repouso | ~0 % | ~0 % |

### Servidor sob carga

| Teste | File Browser | NUVORA |
|---|---|---|
| Listar pasta com 5 000 itens (200 pedidos, 10 em paralelo) | 34 req/s · 36,1 s CPU · pico 127 MB | 32 req/s · 39,1 s CPU · pico 129 MB |
| Listar raiz (2 000 pedidos, 50 em paralelo) | 11 239 req/s | 11 005 req/s |
| Pesquisa em 25 000 ficheiros (1 pedido) | 0,27 s | 0,28 s |
| Pesquisa (10 pedidos, 5 em paralelo) | 10 req/s · 5,1 s CPU | 10 req/s · 5,2 s CPU |
| Transferir 256 MB | 0,41 s | 0,38 s |
| Transferir pasta de 5 000 itens em ZIP | 1,17 s | 1,06 s |
| Carregar 100 MB | 0,58 s | 0,41 s |
| 60 miniaturas a frio, em paralelo | 2,75 s · 10,0 s CPU · pico 280 MB | 2,43 s · 9,0 s CPU · pico 271 MB |
| `index.html` (2 000 pedidos, 50 em paralelo) | 7 032 req/s | 7 224 req/s |

Só na NUVORA (mesmos 25 000 ficheiros):

| Teste | Resultado |
|---|---|
| Recentes (1 pedido) | 0,23 s |
| Recentes (20 pedidos, 5 em paralelo) | 12 req/s · 8,5 s CPU |
| Acesso rápido (20 pedidos, 5 em paralelo) | 12 req/s · 8,7 s CPU |
| Acesso rápido ao abrir a raiz no browser | **792 ms** |
| Eliminar pasta com 1 000 itens (para o Lixo) | 0,03 s |

### Frontend

| | File Browser | NUVORA |
|---|---:|---:|
| Ecrã de login: pedidos | 9 | 13 |
| Ecrã de login: transferido | 527 KB | 611 KB |
| CSS principal (servido sem compressão) | 66 KB | 118 KB |
| Pasta com 5 000 itens: primeiros itens visíveis | 399 ms | 440 ms |
| Pasta com 5 000 itens: JSON transferido | 882 KB | 882 KB |

## Conclusões

1. **Nas funções comuns, a NUVORA tem o mesmo desempenho que o original.** As
   diferenças (±10 %) estão dentro do ruído da medição. As correcções de
   segurança (revogação de sessões, limite de tentativas, cabeçalhos) não têm
   custo mensurável.
2. **O tamanho piorou muito, e por uma razão evitável:** para o editor funcionar
   sem CDN externa (exigência da CSP), passaram a ser empacotados **todos** os
   modos, temas, workers e snippets do editor Ace: 1 724 ficheiros, 27 MB,
   embutidos no binário.
3. **As funcionalidades novas que percorrem a árvore (Recentes, Acesso rápido)
   custam ~0,4 s de CPU por pedido com 25 000 ficheiros**, e o custo cresce com o
   número de ficheiros. O Acesso rápido é pedido sempre que se abre a raiz.
4. Os maiores custos **herdados do original**:
   - a listagem abre cada ficheiro para ler 512 bytes (detecção do tipo pelo
     conteúdo, ligada por omissão);
   - a API não comprime as respostas JSON;
   - a pesquisa percorre o disco inteiro em cada pedido;
   - o build "legacy" duplica todo o JavaScript para browsers antigos.

## Melhorias aplicadas (1, 2, 3, 4 e 7)

Medido depois, com o mesmo método e os mesmos dados:

| | Antes | Depois |
|---|---:|---:|
| Imagem Docker | 101 MB | **52,8 MB** |
| Binário | 66,5 MB | **34,3 MB** |
| Frontend compilado (`dist`) | 47,8 MB, 3 234 ficheiros | **11 MB, 553 ficheiros** |
| Listar pasta com 5 000 itens | 32 req/s · 39,1 s CPU · pico 129 MB | **53 req/s · 24,8 s CPU · pico 113 MB** |
| JSON da pasta com 5 000 itens (transferido) | 902 KB | **29,5 KB** (gzip) |
| Ecrã de login: transferido | 611 KB | **453 KB** (CSS 28 KB, cache `immutable`) |

O editor continua a colorir as linguagens incluídas (p. ex. Go); as outras abrem
como texto simples.

### Índice de ficheiros (propostas 5 e 6)

Recentes, Acesso rápido e pesquisa passaram a usar um índice em memória
(`fileindex/`) em vez de percorrerem o disco em cada pedido:

- é construído no primeiro pedido (0,22 s para 25 000 ficheiros);
- cada alteração feita através da NUVORA (carregar, criar, mudar o nome, mover,
  copiar, apagar, restaurar do Lixo, comandos) faz voltar a ler só os caminhos
  alterados, no pedido seguinte;
- alterações feitas directamente no disco aparecem na reconstrução em segundo
  plano, que um pedido inicia quando o índice tem mais de 5 minutos; até lá
  continua a ser servida a versão anterior;
- as regras de acesso e o Lixo são aplicados a cada pedido, por utilizador;
- limite de 1 000 000 de entradas por índice (cerca de 100 bytes cada).

Medido com 25 400 entradas, 5 pedidos em paralelo:

| | Antes (percorre o disco) | Com índice |
|---|---:|---:|
| Recentes | 12 req/s · ~425 ms de CPU por pedido | **164 req/s · 34 ms** |
| Acesso rápido | 12 req/s · ~435 ms de CPU por pedido | **153 req/s · 33 ms** |
| Pesquisa | 10 req/s · ~520 ms de CPU por pedido | **210 req/s · 24 ms** |
| RAM do processo com o índice | 13 MB | 27 MB |

Também deixa de haver o limite de 20 000 entradas que podia esconder ficheiros
recentes em árvores grandes.

### Outros pontos (proposta 8)

- **Legendas:** as listagens deixaram de procurar legendas para cada vídeo (era
  uma volta à pasta por vídeo). As legendas são procuradas só quando o vídeo é
  aberto, que é onde são usadas.
- **Miniaturas:** além do número de processos (`--imageProcessors`, 4), os
  redimensionamentos em curso não podem ocupar mais de `--imageMemory` MB de
  imagens descodificadas (512 por omissão; uma foto de 24 megapíxeis ocupa
  ~96 MB). Uma imagem maior que o limite é processada sozinha. Um
  redimensionamento pára se o browser deixar de pedir a miniatura (p. ex. ao
  mudar de pasta). Em servidores com 1 GB de RAM, recomenda-se `--imageMemory 256`.
- **Traduções:** o pacote inicial traz só pt-PT e inglês (recurso); as outras
  línguas e os formatos de data do dayjs carregam-se quando o utilizador as
  escolhe. Ecrã de login: 453 KB → **295 KB** transferidos.
- **Paginação de listagens muito grandes: não aplicada.** Medido com 50 000
  itens numa pasta: ler a pasta 0,30 s, gerar o JSON 0,12 s, 314 KB transferidos
  com gzip. Ordenar exige ler a pasta inteira, por isso a paginação só pouparia a
  geração do JSON e parte da transferência, e obrigaria a refazer a selecção de
  todos os itens, a navegação por teclado e os contadores no frontend (que já
  desenha a lista aos poucos). Fica como hipótese se aparecerem pastas com
  centenas de milhares de itens.

## Melhorias propostas

Ordenadas por relação ganho/esforço. Todas foram aplicadas, excepto a paginação do ponto 8 (ver
acima).

### 1. Empacotar só os modos de editor necessários — *pequeno esforço, grande ganho*

Problema: `ace-builds/esm-resolver` regista 494 módulos (+ versões legacy + `.gz`).
Proposta: registar só os modos usados com mais frequência (texto, Markdown, JSON,
YAML, HTML, CSS, JS/TS, Go, Python, shell, SQL, XML, Dockerfile, INI...), os temas
oferecidos nas definições e sem workers de validação (`useWorker: false`).
Ganho estimado: imagem de ~101 MB → ~60 MB; `dist` de 3 234 → ~350 ficheiros;
compilação mais rápida.

### 2. Comprimir as respostas da API — *pequeno esforço, grande ganho em redes lentas*

Problema: `renderJSON` escreve JSON em bruto; listar 5 000 itens envia 882 KB.
Proposta: middleware gzip para respostas `application/json` acima de ~1 KB
(`compress/gzip` ou `klauspost/compress`, que já é dependência).
Ganho medido com o mesmo JSON: 882 KB → 32 KB com gzip (≈28×). Atrás do Caddy
incluído basta acrescentar `encode` às respostas da API (já está: o ganho existe
hoje só para quem usa o perfil `https`).

### 3. Comprimir também o CSS e servir os assets com cache longa — *pequeno esforço*

- `vite-plugin-compression2` só comprime `.js`: incluir `.css`, `.svg`, `.json`
  (CSS: 118 KB → 28 KB).
- Os ficheiros em `/static/assets/` têm hash no nome: servi-los com
  `Cache-Control: public, max-age=31536000, immutable` (hoje 1 dia), para que as
  visitas seguintes não peçam nada.

### 4. Ler o cabeçalho dos ficheiros só quando a extensão não chega — *pequeno esforço*

Problema: com a detecção pelo conteúdo ligada (omissão), cada listagem abre e lê
todos os ficheiros. Medido: 5 000 ficheiros, 26 ms → **68 ms** (2,6×) e o dobro da
memória alocada.
Proposta: em `detectType`, só ler os 512 bytes quando a extensão não dá um tipo
decisivo (sem extensão ou tipo desconhecido); `.txt`, `.jpg`, `.mp4`, `.pdf`...
não precisam. Mesmo resultado, ~2,5× mais rápido em pastas grandes.

### 5. Índice em memória para Recentes e Acesso rápido — *esforço médio*

Problema: cada pedido percorre a árvore do utilizador (~0,4 s de CPU para 25 000
ficheiros; linear no número de ficheiros). Além disso a pesquisa dos Recentes pára
nas 20 000 entradas, por isso em árvores maiores **pode omitir ficheiros recentes**.
Propostas, por ordem de esforço:
- a) cache por utilizador com validade curta (p. ex. 60 s), invalidada quando o
  próprio utilizador escreve, apaga ou move: corta quase todo o custo com uma
  dúzia de linhas;
- b) índice incremental (actualizado nas escritas feitas pela NUVORA e
  reconstruído em segundo plano periodicamente) que também serviria a pesquisa.

### 6. Pesquisa com índice — *esforço maior*

Herdado: cada pesquisa percorre o disco (0,27 s para 25 000 ficheiros; com 1
milhão serão ~10 s e muito I/O). O índice da proposta 5b resolve também isto.
Até lá: limitar pesquisas simultâneas por utilizador e cancelar a pesquisa quando
o cliente desiste (contexto do pedido).

### 7. Remover o build "legacy" — *pequeno esforço*

O `@vitejs/plugin-legacy` gera uma segunda cópia de todo o JavaScript para
browsers anteriores a ~2020 (20 MB no `dist` da NUVORA). Todos os browsers
suportados hoje carregam a versão moderna. Removê-lo reduz o `dist` para menos de
metade e acelera a compilação.

### 8. Outros pontos herdados (menor prioridade)

- **Legendas de vídeo:** para cada vídeo numa listagem, a pasta inteira é
  percorrida à procura de legendas (custo quadrático em pastas com muitos vídeos).
  Calcular uma vez por listagem.
- **Miniaturas:** 60 fotografias a frio → pico de 280 MB. Limitar o número de
  redimensionamentos em paralelo de acordo com a RAM disponível
  (`--img-processors`) e documentar o valor recomendado.
- **Traduções:** o ficheiro `i18n` (173 KB comprimidos) traz todas as línguas;
  carregar só a do utilizador.
- **Listagens muito grandes:** a API devolve sempre a pasta inteira; para pastas
  com dezenas de milhares de itens, paginação na API.

## Como repetir

Os scripts usados (Dockerfile do original e `run.sh`) não fazem parte do
repositório. Para repetir: compilar os dois com as mesmas etapas do `Dockerfile`,
criar o mesmo conjunto de dados num volume, e medir com `hey` reiniciando o
contentor entre testes e lendo `/sys/fs/cgroup/memory.peak` e `cpu.stat`.
