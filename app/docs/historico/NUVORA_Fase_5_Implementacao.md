# NUVORA — Fase 5: Funcionalidades avançadas

## Âmbito desta entrega
Esta fase moderniza visualmente as experiências avançadas já existentes no File Browser, sem inventar endpoints ou alterar contratos da API.

### Componentes existentes identificados
- `views/files/Preview.vue`: preview de EPUB, CSV, imagens, áudio, vídeo, PDF e ficheiros sem preview.
- `views/files/Editor.vue`: editor Ace, edição de texto e preview Markdown sanitizado com DOMPurify.
- `components/prompts/Share.vue`: criação, listagem, cópia e remoção de links partilhados; duração e palavra-passe.
- `components/prompts/UploadFiles.vue` e `css/upload-files.css`: fila e progresso de uploads.

## Alterações desta entrega
- Novo `frontend/src/css/nuvora-advanced.css` com ajustes visuais para preview, editor, partilha e fila de upload.
- Importação do novo CSS em `frontend/src/css/styles.css`.
- Layouts, cores, superfícies, bordas, espaçamentos e estados responsivos alinhados à marca NUVORA.

## Preservado
- Componentes Vue e respectivas regras de negócio.
- API e stores Pinia.
- Permissões existentes.
- Mecanismos de preview, edição, partilha e upload já implementados.
- Sanitização do preview Markdown.

## Limites
Esta entrega é uma modernização visual. Não acrescenta QR Code, novas políticas de expiração, conversão de documentos ou novos tipos de preview sem suporte do backend. A interface de partilha continua limitada às opções suportadas pela API actual.

## Aplicação
Extrair o patch na raiz do repositório, preservando os caminhos. Fazer backup de `frontend/src/css/styles.css` antes de substituir.

## Validação
Na pasta `frontend`, com Node.js 24+ e pnpm 10+:

```bash
pnpm install --frozen-lockfile
pnpm run typecheck
pnpm run lint
pnpm run test
pnpm run build
```

Validar manualmente preview PDF/imagem/áudio/vídeo/CSV/EPUB, editor Ace, preview Markdown, salvar, alertas de alterações não guardadas, criar/copiar/remover partilhas e progresso/cancelamento de uploads.
