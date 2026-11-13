import { existsSync, readFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import postcss, { type AcceptedPlugin, type Plugin, type Root } from "postcss";
import customMedia from "postcss-custom-media";

// breakpoints.css sits next to this module in dist/ once built, and in styles/ when run from source.
const moduleDir = dirname(fileURLToPath(import.meta.url));

function readBreakpoints(): string {
  const file = [join(moduleDir, "breakpoints.css"), join(moduleDir, "styles", "breakpoints.css")].find(existsSync);
  if (!file) throw new Error("breakpoints.css not found next to the postcss module or in styles/");
  return readFileSync(file, "utf8");
}

// postcss-custom-media only sees definitions in the same file, so prepend the shared ones to every stylesheet.
const globalBreakpoints: Plugin = {
  postcssPlugin: "es-global-breakpoints",
  Once(root: Root) {
    root.prepend(postcss.parse(readBreakpoints()).nodes);
  },
};

// The PostCSS plugin list for named breakpoints (ADR 0005). Apps and the design system's own Vite config use it.
export function breakpointPlugins(): AcceptedPlugin[] {
  return [globalBreakpoints, customMedia()];
}
