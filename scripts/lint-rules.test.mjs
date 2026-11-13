// T-157 / ADR 0005. Run: node --test scripts/lint-rules.test.mjs
import { test } from "node:test";
import assert from "node:assert/strict";
import { createRequire } from "node:module";
import path from "node:path";
import { fileURLToPath } from "node:url";

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..");
const require = createRequire(path.join(root, "package.json"));
const stylelint = require("stylelint");
const config = (await import(path.join(root, "stylelint.config.mjs"))).default;

const dsConfig = (await import(path.join(root, "stylelint.ds.config.mjs"))).default;

const lintDs = (code, file = "apps/design-system/src/x.module.css") =>
  stylelint.lint({ code, codeFilename: path.join(root, file), config: dsConfig });

const lint = (code, file = "apps/client/src/pages/Fixture.module.css") =>
  stylelint.lint({ code, codeFilename: path.join(root, file), config });

for (const file of ["apps/client/src/pages/Fixture.module.css", "apps/guest/src/pages/Fixture.module.css"]) {
  test(`Stylelint refuses a raw width media query in ${file}`, async () => {
    const r = await lint("@media (max-width: 600px) { .a { display: none } }\n", file);
    assert.equal(r.errored, true);
  });
}

for (const query of ["(min-width: 50em)", "(max-width: 40rem)", "(min-height: 30em)"]) {
  test(`Stylelint refuses an em/rem size media query ${query}`, async () => {
    const r = await lint(`@media ${query} { .a { display: none } }\n`);
    assert.equal(r.errored, true);
  });
}

for (const query of ["(max-width: 600px)", "(min-width: 50em)"]) {
  test(`Design-system Stylelint refuses ${query}`, async () => {
    const r = await lintDs(`@media ${query} { .a { display: none } }\n`);
    assert.equal(r.errored, true);
  });
}

for (const query of ["(--es-narrow)", "(prefers-reduced-motion: reduce)"]) {
  test(`Design-system Stylelint accepts ${query}`, async () => {
    const r = await lintDs(`@media ${query} { .a { display: none } }\n`);
    assert.equal(r.errored, false, JSON.stringify(r.results[0].warnings));
  });
}

test("Stylelint accepts a named breakpoint", async () => {
  const r = await lint("@media (--es-narrow) { .a { display: none } }\n");
  assert.equal(r.errored, false, JSON.stringify(r.results[0].warnings));
});

test("Stylelint accepts other media features", async () => {
  const r = await lint("@media (prefers-reduced-motion: reduce) { .a { display: none } }\n");
  assert.equal(r.errored, false, JSON.stringify(r.results[0].warnings));
});

for (const app of ["client", "guest"]) {
  test(`${app} Vite config resolves --es-narrow to max-width: 600px`, async () => {
    const appDir = path.join(root, "apps", app);
    const appRequire = createRequire(path.join(appDir, "package.json"));
    const vite = await import(appRequire.resolve("vite"));
    const resolved = await vite.resolveConfig(
      { root: appDir, configFile: path.join(appDir, "vite.config.ts"), logLevel: "silent" },
      "build",
    );
    const out = await vite.preprocessCSS(
      "@media (--es-narrow) { .a { display: none } }\n",
      path.join(appDir, "src/fixture.css"),
      resolved,
    );
    assert.match(out.code, /max-width:\s*600px/);
    assert.doesNotMatch(out.code, /--es-narrow/);
  });
}
