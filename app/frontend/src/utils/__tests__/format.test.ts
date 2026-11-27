import { afterEach, describe, expect, it } from "vitest";
import i18n from "@/i18n";
import { fileKind, formatDate, formatSize, greeting } from "../format";

describe("formatSize", () => {
  it("usa vírgula decimal e base 1024", () => {
    expect(formatSize(0)).toBe("0 B");
    expect(formatSize(1536)).toBe("1,5 KB");
    expect(formatSize(4.2 * 1024 * 1024)).toBe("4,2 MB");
    expect(formatSize(148.5 * 1024 ** 3)).toBe("149 GB");
    expect(formatSize(-1)).toBe("—");
  });
});

describe("formatDate", () => {
  const now = new Date(2026, 10, 25, 18, 0);
  it("mostra Hoje e Ontem com hora de 24 h", () => {
    expect(formatDate(new Date(2026, 10, 25, 14, 32), now)).toBe("Hoje, 14:32");
    expect(formatDate(new Date(2026, 10, 24, 9, 5), now)).toBe("Ontem, 09:05");
  });
  it("mostra data curta em pt-PT", () => {
    expect(formatDate(new Date(2026, 10, 22, 8, 0), now)).toBe("22 nov 2026");
    expect(formatDate("not a date", now)).toBe("—");
  });
});

describe("fileKind", () => {
  it("classifica pastas e extensões conhecidas", () => {
    expect(fileKind("Docs", true)).toEqual({ label: "Pasta", tone: "folder" });
    expect(fileKind("a.PDF", false).tone).toBe("pdf");
    expect(fileKind("b.xlsx", false).label).toBe("Excel");
    expect(fileKind("c.mp3", false).label).toBe("Áudio");
  });
  it("usa a extensão em maiúsculas para tipos desconhecidos", () => {
    expect(fileKind("x.abc", false)).toEqual({ label: "ABC", tone: "other" });
    expect(fileKind("README", false).label).toBe("Ficheiro");
  });
});

describe("greeting", () => {
  it("varia com a hora", () => {
    expect(greeting(new Date(2026, 0, 1, 9))).toBe("Bom dia");
    expect(greeting(new Date(2026, 0, 1, 15))).toBe("Boa tarde");
    expect(greeting(new Date(2026, 0, 1, 23))).toBe("Boa noite");
  });
});

describe("outras línguas", () => {
  const setLocale = (l: string) =>
    // @ts-expect-error incorrect type when legacy
    (i18n.global.locale.value = l);
  afterEach(() => setLocale("pt-pt"));

  it("usa as traduções e o formato do inglês", () => {
    setLocale("en");
    const now = new Date(2026, 10, 25, 18, 0);
    expect(formatSize(1536)).toBe("1.5 KB");
    expect(formatDate(new Date(2026, 10, 25, 14, 32), now)).toBe(
      "Today, 14:32"
    );
    expect(formatDate(new Date(2026, 10, 22, 8, 0), now)).toBe("Nov 22, 2026");
    expect(fileKind("Docs", true).label).toBe("Folder");
    expect(fileKind("c.mp3", false).label).toBe("Audio");
    expect(greeting(new Date(2026, 0, 1, 9))).toBe("Good morning");
  });
});
