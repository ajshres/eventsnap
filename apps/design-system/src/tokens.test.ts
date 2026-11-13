// Theming rule: component CSS reads colours, fonts and font sizes only from semantic tokens
// (theme.css, typography.css), so a theme or type-scale change never needs a component edit.
import { existsSync, readdirSync, readFileSync, statSync } from "node:fs";
import { join, relative } from "node:path";

const root = __dirname;
const layers = ["atoms", "molecules", "organisms", "templates"];
const baseColour = /--es-(white|black|teal|sand|ink|rust|wheat|gold|indigo|rose|sky)\b/;
const baseFont = /--es-font-family-/;
const rawColour = /#[0-9a-f]{3,8}\b|rgba?\(|hsla?\(/i;
const baseFontSize = /--es-font-size-|--es-font-scale-|font-size:\s*[\d.]+(px|rem|em)/;

const readStyle = (f: string) => (existsSync(join(root, "styles", f)) ? readFileSync(join(root, "styles", f), "utf8") : "");

function cssFiles(dir: string): string[] {
  return readdirSync(dir).flatMap((name) => {
    const p = join(dir, name);
    return statSync(p).isDirectory() ? cssFiles(p) : name.endsWith(".css") ? [p] : [];
  });
}

it("component CSS uses semantic tokens for colour, font and font size", () => {
  const violations: string[] = [];
  for (const layer of layers) {
    for (const file of cssFiles(join(root, layer))) {
      readFileSync(file, "utf8").split("\n").forEach((line, i) => {
        if (rawColour.test(line) || baseColour.test(line) || baseFont.test(line) || baseFontSize.test(line)) {
          violations.push(`${relative(root, file)}:${i + 1}  ${line.trim()}`);
        }
      });
    }
  }
  expect(violations).toEqual([]);
});

it("every semantic token points at a defined token", () => {
  const read = (f: string) => readFileSync(join(root, "styles", f), "utf8");
  const all = ["base-tokens.css", "theme.css", "typography.css", "component-tokens.css"].map(readStyle).join("\n");
  const defined = new Set([...all.matchAll(/(--es-[\w-]+)\s*:/g)].map((m) => m[1]));
  const semantic = read("theme.css") + read("typography.css") + read("base-tokens.css");
  const missing = [...semantic.matchAll(/var\((--es-[\w-]+)\)/g)].map((m) => m[1]).filter((t) => !defined.has(t));
  expect(missing).toEqual([]);
});

it("every token a component reads is defined", () => {
  const all = ["base-tokens.css", "theme.css", "typography.css", "component-tokens.css"].map((f) => readStyle(f)).join("\n");
  const defined = new Set([...all.matchAll(/(--es-[\w-]+)\s*:/g)].map((m) => m[1]));
  const missing: string[] = [];
  for (const layer of layers) {
    for (const file of cssFiles(join(root, layer))) {
      for (const [, t] of readFileSync(file, "utf8").matchAll(/var\((--es-[\w-]+)\)/g)) {
        if (!defined.has(t)) missing.push(`${relative(root, file)} uses undefined ${t}`);
      }
    }
  }
  expect(missing).toEqual([]);
});

it("defines the 48px and 64px space tokens", () => {
  const css = readFileSync(join(root, "styles", "base-tokens.css"), "utf8");
  expect(css).toMatch(/--es-space-12:\s*48px/);
  expect(css).toMatch(/--es-space-16:\s*64px/);
});

// T-004: component tokens (ADR 0004). Each defaults to a semantic or base-scale token.
const componentTokens = [
  "--es-button-primary-bg",
  "--es-button-primary-bg-hover",
  "--es-button-primary-text",
  "--es-button-secondary-bg",
  "--es-button-secondary-border",
  "--es-button-secondary-border-hover",
  "--es-button-secondary-text",
  "--es-button-outline-bg",
  "--es-button-outline-bg-hover",
  "--es-button-outline-border",
  "--es-button-outline-text",
  "--es-button-danger-bg",
  "--es-button-danger-text",
  "--es-button-radius",
  "--es-button-radius-touch",
  "--es-input-bg",
  "--es-input-bg-disabled",
  "--es-input-text",
  "--es-input-placeholder",
  "--es-input-border",
  "--es-input-border-focus",
  "--es-input-border-invalid",
  "--es-input-radius",
  "--es-input-radius-touch",
  "--es-input-radius-compact",
];

describe("component tokens", () => {
  const css = readStyle("component-tokens.css");

  it.each(componentTokens)("%s is defined as a var() reference to an --es- token", (token) => {
    const escaped = token.replace(/[-]/g, "\\-");
    expect(css).toMatch(new RegExp(`${escaped}:\\s*var\\(--es-[\\w-]+\\)\\s*;`));
  });

  it("holds no raw colour values", () => {
    expect(css).not.toBe("");
    expect(rawColour.test(css)).toBe(false);
  });

  it("is imported by the styles entry", () => {
    expect(readStyle("index.css")).toMatch(/@import\s+"\.\/component-tokens\.css"/);
  });

  it.each(["Button", "Input", "Textarea", "Select"])(
    "%s.module.css reads no semantic colour or radius token directly",
    (name) => {
      const file = join(root, "atoms", name, `${name}.module.css`);
      const violations = readFileSync(file, "utf8")
        .split("\n")
        .filter((line) => /--es-color-|--es-radius-/.test(line));
      expect(violations).toEqual([]);
    },
  );
});

describe("layout tokens", () => {
  const base = readStyle("base-tokens.css");
  const desktop = readFileSync(join(root, "templates", "DesktopLayout", "DesktopLayout.module.css"), "utf8");
  const header = readFileSync(join(root, "organisms", "AppHeader", "AppHeader.module.css"), "utf8");

  it.each([
    ["--es-layout-max-width", "1100px"],
    ["--es-layout-gutter", "40px"],
    ["--es-header-height", "68px"],
  ])("base-tokens.css defines %s as %s, today's raw value", (token, value) => {
    expect(base).toMatch(new RegExp(`${token}:\\s*${value};`));
  });

  it("DesktopLayout reads the max width and gutter tokens, not raw values", () => {
    expect(desktop).toContain("var(--es-layout-max-width)");
    expect(desktop).toContain("var(--es-layout-gutter)");
    expect(desktop).not.toContain("1100px");
    expect(desktop).not.toContain("var(--es-space-10)");
  });

  it("AppHeader reads the header height and gutter tokens, not raw values", () => {
    expect(header).toContain("var(--es-header-height)");
    expect(header).toContain("var(--es-layout-gutter)");
    expect(header).not.toContain("var(--es-size-header)");
    expect(header).not.toContain("var(--es-space-10)");
  });
});
