// Named breakpoints (ADR 0005): width media queries use @custom-media names, never raw px.
import { existsSync, readdirSync, readFileSync, statSync } from "node:fs";
import { join, relative } from "node:path";

const root = __dirname;
const pkgRoot = join(root, "..");
const breakpointsPath = join(root, "styles", "breakpoints.css");
const readBreakpoints = () => (existsSync(breakpointsPath) ? readFileSync(breakpointsPath, "utf8") : "");

function moduleCss(dir: string): string[] {
  return readdirSync(dir).flatMap((name) => {
    const p = join(dir, name);
    return statSync(p).isDirectory() ? moduleCss(p) : name.endsWith(".module.css") ? [p] : [];
  });
}

describe("breakpoints", () => {
  it("defines --es-narrow at 600px and --es-phone-small at 360px", () => {
    const css = readBreakpoints();
    expect(css).toMatch(/@custom-media\s+--es-narrow\s+\(max-width:\s*600px\)\s*;/);
    expect(css).toMatch(/@custom-media\s+--es-phone-small\s+\(max-width:\s*360px\)\s*;/);
  });

  it("no component CSS module uses a raw px width media query", () => {
    const violations: string[] = [];
    for (const file of moduleCss(root)) {
      readFileSync(file, "utf8").split("\n").forEach((line, i) => {
        if (/@media[^{]*(min-|max-)?(width|height)\s*:\s*[\d.]+px/.test(line)) {
          violations.push(`${relative(root, file)}:${i + 1}  ${line.trim()}`);
        }
      });
    }
    expect(violations).toEqual([]);
  });

  it("the narrow and phone-small names are used by the layouts", () => {
    const all = moduleCss(root).map((f) => readFileSync(f, "utf8")).join("\n");
    expect(all).toContain("@media (--es-narrow)");
    expect(all).toContain("@media (--es-phone-small)");
  });

  it("postcss-custom-media resolves the names to the px widths", async () => {
    const postcss = (await import(/* @vite-ignore */ ["postcss"][0])).default;
    const customMedia = (await import(/* @vite-ignore */ ["postcss-custom-media"][0])).default;
    const source = `${readBreakpoints()}\n@media (--es-narrow) { .a { gap: 0; } }\n@media (--es-phone-small) { .b { gap: 0; } }`;
    const out = (await postcss([customMedia()]).process(source, { from: undefined })).css;
    expect(out).toContain("max-width: 600px");
    expect(out).toContain("max-width: 360px");
    expect(out).not.toContain("--es-narrow");
  });

  it("package.json exports ./breakpoints.css for the apps", () => {
    const pkg = JSON.parse(readFileSync(join(pkgRoot, "package.json"), "utf8"));
    expect(Object.keys(pkg.exports)).toContain("./breakpoints.css");
  });

  it("the exported breakpointPlugins() resolves --es-narrow without needing definitions in the source", async () => {
    const postcss = (await import(/* @vite-ignore */ ["postcss"][0])).default;
    const { breakpointPlugins } = await import("./postcss");
    const source = "@media (--es-narrow) { a { color: red } }";
    const out = (await postcss(breakpointPlugins()).process(source, { from: undefined })).css;
    expect(out).toContain("max-width: 600px");
    expect(out).not.toContain("@custom-media");
    expect(out).not.toContain("--es-narrow");
  });

  it("package.json exports ./postcss from a built file in dist/", () => {
    const pkg = JSON.parse(readFileSync(join(pkgRoot, "package.json"), "utf8"));
    const target = pkg.exports["./postcss"];
    const file = typeof target === "string" ? target : target?.import ?? target?.default;
    expect(file).toMatch(/^\.\/dist\/.+\.js$/);
  });
});
