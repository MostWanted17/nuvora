/**
 * NUVORA — formatação pt-PT para tamanhos, datas e tipos de ficheiro.
 * Regras do design system: vírgula decimal ("2,4 MB"), relógio de 24 h,
 * datas curtas ("24 nov 2026", "Hoje, 14:32", "Ontem, 17:45").
 */

const UNITS = ["B", "KB", "MB", "GB", "TB", "PB"];
const MONTHS = [
  "jan",
  "fev",
  "mar",
  "abr",
  "mai",
  "jun",
  "jul",
  "ago",
  "set",
  "out",
  "nov",
  "dez",
];

/** Tamanho em base 1024 com vírgula decimal: 1536 → "1,5 KB". */
export function formatSize(bytes: number): string {
  if (!Number.isFinite(bytes) || bytes < 0) return "—";
  let value = bytes;
  let unit = 0;
  while (value >= 1024 && unit < UNITS.length - 1) {
    value /= 1024;
    unit++;
  }
  if (unit === 0) return `${value} B`;
  const rounded =
    value >= 100 ? Math.round(value) : Math.round(value * 10) / 10;
  return `${String(rounded).replace(".", ",")} ${UNITS[unit]}`;
}

const pad = (n: number) => String(n).padStart(2, "0");

function sameDay(a: Date, b: Date) {
  return (
    a.getFullYear() === b.getFullYear() &&
    a.getMonth() === b.getMonth() &&
    a.getDate() === b.getDate()
  );
}

/** "Hoje, 14:32" · "Ontem, 17:45" · "24 nov 2026". */
export function formatDate(input: string | Date, now: Date = new Date()) {
  const date = input instanceof Date ? input : new Date(input);
  if (Number.isNaN(date.getTime())) return "—";
  const time = `${pad(date.getHours())}:${pad(date.getMinutes())}`;
  if (sameDay(date, now)) return `Hoje, ${time}`;
  const yesterday = new Date(now);
  yesterday.setDate(now.getDate() - 1);
  if (sameDay(date, yesterday)) return `Ontem, ${time}`;
  return `${pad(date.getDate())} ${MONTHS[date.getMonth()]} ${date.getFullYear()}`;
}

export type FileTone =
  | "folder"
  | "pdf"
  | "doc"
  | "sheet"
  | "slide"
  | "image"
  | "media"
  | "archive"
  | "code"
  | "text"
  | "other";

export interface FileKind {
  label: string;
  tone: FileTone;
}

const EXT: Record<string, FileKind> = {};
const add = (exts: string[], kind: FileKind) =>
  exts.forEach((e) => (EXT[e] = kind));

add(["pdf"], { label: "PDF", tone: "pdf" });
add(["doc", "docx", "odt", "rtf"], { label: "Word", tone: "doc" });
add(["xls", "xlsx", "ods", "csv"], { label: "Excel", tone: "sheet" });
add(["ppt", "pptx", "odp", "key"], { label: "PowerPoint", tone: "slide" });
add(["png", "jpg", "jpeg", "gif", "webp", "svg", "bmp", "heic", "avif"], {
  label: "Imagem",
  tone: "image",
});
add(["mp4", "mov", "mkv", "avi", "webm"], { label: "Vídeo", tone: "media" });
add(["mp3", "wav", "flac", "ogg", "m4a", "aac"], {
  label: "Áudio",
  tone: "media",
});
add(["zip", "rar", "7z", "tar", "gz", "bz2", "xz", "tgz"], {
  label: "ZIP",
  tone: "archive",
});
add(
  [
    "js",
    "ts",
    "json",
    "go",
    "py",
    "vue",
    "html",
    "css",
    "sh",
    "yml",
    "yaml",
    "xml",
    "sql",
    "java",
    "c",
    "cpp",
    "rs",
    "php",
  ],
  { label: "Código", tone: "code" }
);
add(["txt", "md", "log", "ini", "conf"], { label: "Texto", tone: "text" });

/** Classifica um item para o ícone colorido e a coluna "Tipo". */
export function fileKind(name: string, isDir: boolean): FileKind {
  if (isDir) return { label: "Pasta", tone: "folder" };
  const dot = name.lastIndexOf(".");
  const ext = dot > 0 ? name.slice(dot + 1).toLowerCase() : "";
  return (
    EXT[ext] ?? { label: ext ? ext.toUpperCase() : "Ficheiro", tone: "other" }
  );
}

/** "Bom dia" / "Boa tarde" / "Boa noite" conforme a hora local. */
export function greeting(now: Date = new Date()) {
  const h = now.getHours();
  if (h >= 6 && h < 12) return "Bom dia";
  if (h >= 12 && h < 20) return "Boa tarde";
  return "Boa noite";
}
