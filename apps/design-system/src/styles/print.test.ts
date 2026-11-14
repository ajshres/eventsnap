import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';
import postcss, { type Rule } from 'postcss';
import { describe, expect, it } from 'vitest';

type Spec = [number, number, number];

function splitTopLevel(text: string): string[] {
  const parts: string[] = [];
  let depth = 0;
  let cur = '';
  for (const ch of text) {
    if (ch === '(' || ch === '[') depth++;
    if (ch === ')' || ch === ']') depth--;
    if (ch === ',' && depth === 0) {
      parts.push(cur.trim());
      cur = '';
    } else cur += ch;
  }
  if (cur.trim()) parts.push(cur.trim());
  return parts;
}

function add(a: Spec, b: Spec): Spec {
  return [a[0] + b[0], a[1] + b[1], a[2] + b[2]];
}

function compare(a: Spec, b: Spec): number {
  for (let i = 0; i < 3; i++) if (a[i] !== b[i]) return a[i] - b[i];
  return 0;
}

// Minimal specificity for what print.css uses: types, attributes, `*`,
// :has()/:is() (most specific argument) and :where() (zero).
function specificity(selector: string): Spec {
  let total: Spec = [0, 0, 0];
  let i = 0;
  while (i < selector.length) {
    const ch = selector[i];
    if (ch === '[') {
      i = selector.indexOf(']', i) + 1;
      total = add(total, [0, 1, 0]);
    } else if (ch === '.') {
      i++;
      while (i < selector.length && /[\w-]/.test(selector[i])) i++;
      total = add(total, [0, 1, 0]);
    } else if (ch === '#') {
      i++;
      while (i < selector.length && /[\w-]/.test(selector[i])) i++;
      total = add(total, [1, 0, 0]);
    } else if (ch === ':') {
      i++;
      let name = '';
      while (i < selector.length && /[\w-]/.test(selector[i])) name += selector[i++];
      if (selector[i] === '(') {
        let depth = 0;
        const start = i + 1;
        for (; i < selector.length; i++) {
          if (selector[i] === '(') depth++;
          if (selector[i] === ')' && --depth === 0) break;
        }
        const args = splitTopLevel(selector.slice(start, i));
        i++;
        if (name === 'where') continue;
        if (name === 'has' || name === 'is' || name === 'not') {
          const best = args.map(specificity).sort(compare).pop() ?? [0, 0, 0];
          total = add(total, best);
        } else total = add(total, [0, 1, 0]);
      } else total = add(total, [0, 1, 0]);
    } else if (ch === '*') {
      i++;
    } else if (/[a-zA-Z]/.test(ch)) {
      while (i < selector.length && /[\w-]/.test(selector[i])) i++;
      total = add(total, [0, 0, 1]);
    } else i++; // whitespace and combinators
  }
  return total;
}

const css = readFileSync(resolve(process.cwd(), 'src/styles/print.css'), 'utf8');

function printRules(): Rule[] {
  const rules: Rule[] = [];
  postcss.parse(css).walkAtRules('media', (at) => {
    if (at.params.trim() === 'print') at.walkRules((r) => void rules.push(r));
  });
  return rules;
}

function selectorsSetting(value: string): string[] {
  return printRules()
    .filter((r) => {
      let hit = false;
      r.walkDecls('visibility', (d) => {
        if (d.value.trim() === value) hit = true;
      });
      return hit;
    })
    .flatMap((r) => splitTopLevel(r.selector));
}

describe('print.css', () => {
  it('shows the print sheet with a higher specificity than the rule hiding the rest of the page', () => {
    const shown = selectorsSetting('visible');
    const hidden = selectorsSetting('hidden');
    expect(shown.length).toBeGreaterThan(0);
    expect(hidden.length).toBeGreaterThan(0);
    for (const s of shown) {
      for (const h of hidden) {
        expect(
          compare(specificity(s), specificity(h)),
          `"${s}" [${specificity(s)}] must out-rank "${h}" [${specificity(h)}]`,
        ).toBeGreaterThan(0);
      }
    }
  });

  it('still positions the print sheet at the top left of the page', () => {
    const rule = printRules().find((r) => r.selector.trim() === '[data-print-sheet]');
    expect(rule).toBeDefined();
    const decls: Record<string, string> = {};
    rule!.walkDecls((d) => void (decls[d.prop] = d.value));
    expect(decls).toMatchObject({ position: 'absolute', top: '0', left: '0' });
  });
});
