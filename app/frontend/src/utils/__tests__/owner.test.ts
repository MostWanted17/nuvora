import { describe, expect, it } from "vitest";
import { normalizeScope, ownerOf } from "../owner";

const users = [
  { id: 1, username: "admin", scope: "." },
  { id: 2, username: "ines", scope: "/ines" },
  { id: 3, username: "equipa", scope: "/ines/equipa/" },
];

describe("normalizeScope", () => {
  it("normaliza a raiz e as barras", () => {
    expect(normalizeScope(".")).toBe("/");
    expect(normalizeScope("")).toBe("/");
    expect(normalizeScope("/a/")).toBe("/a");
    expect(normalizeScope("./a")).toBe("/a");
  });
});

describe("ownerOf", () => {
  const admin = { id: 1, scope: "." };
  it("ficheiros fora de âmbitos de outros são meus", () => {
    expect(ownerOf("/docs/a.txt", admin, users)).toBe("Eu");
  });
  it("usa o âmbito mais longo que contém o caminho", () => {
    expect(ownerOf("/ines/foto.jpg", admin, users)).toBe("ines");
    expect(ownerOf("/ines/equipa/plano.pdf", admin, users)).toBe("equipa");
    expect(ownerOf("/ines", admin, users)).toBe("ines");
  });
  it("não confunde prefixos parciais", () => {
    expect(ownerOf("/inesx/a", admin, users)).toBe("Eu");
  });
  it("caminhos são relativos ao meu âmbito", () => {
    expect(ownerOf("/equipa/x", { id: 2, scope: "/ines" }, users)).toBe(
      "equipa"
    );
    expect(ownerOf("/x", { id: 2, scope: "/ines" }, users)).toBe("Eu");
  });
});
