import { describe, expect, it } from "vitest";
import { readFileSync } from "node:fs";
import { resolve } from "node:path";

const css = readFileSync(
  resolve(__dirname, "../nuvora-responsive.css"),
  "utf8"
);
const normalized = css.replace(/\s+/g, " ");

describe("NUVORA responsive layer", () => {
  it("defines phone and tablet breakpoints", () => {
    expect(normalized).toContain("@media (max-width: 736px)");
    expect(normalized).toContain("@media (max-width: 450px)");
    expect(normalized).toContain("@media (max-width: 1024px)");
  });
  it("supports safe areas and touch-friendly controls", () => {
    expect(normalized).toContain("env(safe-area-inset-bottom)");
    expect(normalized).toContain("--nv-touch-target: 44px");
  });
  it("respects reduced motion", () => {
    expect(normalized).toContain("prefers-reduced-motion: reduce");
  });
});
