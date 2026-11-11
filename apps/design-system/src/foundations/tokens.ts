// Reads tokens straight from the CSS so the Foundations pages can never drift from the real values.
import baseCss from "../styles/base-tokens.css?raw";
import themeCss from "../styles/theme.css?raw";

export type Token = { name: string; value: string };

function parse(css: string): Token[] {
  return [...css.matchAll(/(--es-[\w-]+)\s*:\s*([^;]+);/g)].map((m) => ({ name: m[1], value: m[2].trim() }));
}

export const baseTokens = parse(baseCss);
export const semanticTokens = parse(themeCss);
export const byPrefix = (tokens: Token[], prefix: string) => tokens.filter((t) => t.name.startsWith(prefix));
export const baseColours = baseTokens.filter((t) => t.value.startsWith("#"));
