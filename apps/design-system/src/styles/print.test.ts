import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';
import postcss, { type AtRule, type Rule } from 'postcss';
import { beforeEach, describe, expect, it } from 'vitest';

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

// Minimal specificity for what print.css uses: types, classes, attributes, `*`,
// :has()/:is()/:not() (most specific argument) and :where() (zero).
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

const root = postcss.parse(readFileSync(resolve(process.cwd(), 'src/styles/print.css'), 'utf8'));

function printRules(): Rule[] {
  const rules: Rule[] = [];
  root.walkAtRules('media', (at) => {
    if (at.params.trim() === 'print') at.walkRules((r) => void rules.push(r));
  });
  return rules;
}

function declsOf(rule: Rule): Record<string, string> {
  const out: Record<string, string> = {};
  rule.walkDecls((d) => void (out[d.prop] = d.value.trim()));
  return out;
}

function pageSize(name: string): string | undefined {
  let size: string | undefined;
  root.walkAtRules('page', (at: AtRule) => {
    if (at.params.trim() === name) at.walkDecls('size', (d) => void (size = d.value.trim()));
  });
  return size;
}

function matches(el: Element, rule: Rule): boolean {
  return splitTopLevel(rule.selector).some((s) => el.matches(s));
}

// A page that shows a sheet, plus one without.
//  body > div#app > header#chrome
//       > main#wrap > aside#side, div#sheet[data-print-sheet] > p#inside > span#deep
const el = (id: string) => document.getElementById(id)!;

beforeEach(() => {
  document.body.innerHTML = `
    <div id="app">
      <header id="chrome"><nav id="nav"></nav></header>
      <main id="wrap">
        <aside id="side"></aside>
        <div id="sheet" data-print-sheet><p id="inside"><span id="deep"></span></p></div>
      </main>
    </div>`;
});

describe('print.css, on a page that shows a print sheet', () => {
  it('hides every element that is not the sheet, inside it, or an ancestor of it', () => {
    const rules = printRules().filter((r) => declsOf(r).display === 'none');
    expect(rules.length).toBeGreaterThan(0);
    const hidden = (id: string) => rules.some((r) => matches(el(id), r));
    for (const id of ['chrome', 'nav', 'side']) expect(hidden(id), `#${id} hidden`).toBe(true);
    for (const id of ['sheet', 'inside', 'deep', 'wrap', 'app']) {
      expect(hidden(id), `#${id} kept`).toBe(false);
    }
    expect(document.body.matches(rules.map((r) => r.selector).join(','))).toBe(false);
  });

  it('applies the hide rule only when the body has a sheet', () => {
    const rules = printRules().filter((r) => declsOf(r).display === 'none');
    document.body.innerHTML = '<div id="app"><header id="chrome"></header></div>';
    for (const r of rules) expect(matches(el('chrome'), r)).toBe(false);
  });

  it('lets the ancestors of the sheet flow as plain blocks with no spacing', () => {
    const rules = printRules().filter((r) => declsOf(r).display === 'block');
    expect(rules.length).toBeGreaterThan(0);
    const ancestorRule = (id: string) => rules.filter((r) => matches(el(id), r));
    for (const id of ['wrap', 'app']) {
      const decls = ancestorRule(id).map(declsOf);
      expect(decls.length, `#${id} has a block rule`).toBeGreaterThan(0);
      const merged = Object.assign({}, ...decls);
      expect(merged).toMatchObject({ margin: '0', padding: '0', border: '0', height: 'auto' });
    }
    for (const id of ['wrap', 'app']) {
      const merged = Object.assign({}, ...ancestorRule(id).map(declsOf));
      expect(merged).toMatchObject({ width: 'auto', 'max-width': 'none', 'min-width': '0' });
    }
    for (const id of ['chrome', 'side', 'sheet', 'inside']) {
      expect(ancestorRule(id), `#${id} not an ancestor`).toHaveLength(0);
    }
  });

  it('puts the sheet back in normal flow so its named page applies', () => {
    const rule = printRules().find((r) => r.selector.trim() === '[data-print-sheet]');
    expect(rule).toBeDefined();
    expect(declsOf(rule!).position).toBe('static');
    root.walkDecls('position', (d) => expect(d.value.trim()).not.toBe('absolute'));
  });

  it('never lets another print rule override the sheet rule or hide the sheet', () => {
    const rules = printRules();
    const sheetRule = rules.find((r) => r.selector.trim() === '[data-print-sheet]')!;
    expect(sheetRule).toBeDefined();
    const own = declsOf(sheetRule);
    const sheetSpec = specificity(sheetRule.selector);
    for (const r of rules) {
      if (r === sheetRule || !matches(el('sheet'), r)) continue;
      const decls = declsOf(r);
      expect(decls.display, `${r.selector} must not hide the sheet`).not.toBe('none');
      const conflicts = Object.keys(decls).some((p) => p in own);
      if (!conflicts) continue;
      const best = splitTopLevel(r.selector)
        .filter((s) => el('sheet').matches(s))
        .map(specificity)
        .sort(compare)
        .pop()!;
      expect(compare(sheetSpec, best), `${r.selector} out-ranks the sheet rule`).toBeGreaterThanOrEqual(0);
    }
  });
});

describe('print.css, for the screen preview of a sheet', () => {
  it('removes the preview scaling in print so the sheet prints at full size', () => {
    const rule = printRules().find(
      (r) => r.selector.includes('data-print-preview') && declsOf(r).transform === 'none',
    );
    expect(rule).toBeDefined();
  });
});

describe('print.css, the screen page edge of a preview', () => {
  it('removes the preview outline and shadow in print so the printed page has no edge', () => {
    // !important: PrintPreview's module CSS sets the edge with equal specificity and loads later.
    const important: Record<string, string> = {};
    for (const r of printRules().filter((r) => r.selector.includes('data-print-preview'))) {
      r.walkDecls((d) => {
        if (d.important) important[d.prop] = d.value.trim();
      });
    }
    expect(important['box-shadow']).toBe('none');
    expect(important.outline).toBe('none');
  });
});

describe('print.css page sizes', () => {
  it('prints es-a6 sheets on 105mm by 148mm and es-a4 sheets on A4', () => {
    expect(pageSize('es-a6')).toBe('105mm 148mm');
    expect(pageSize('es-a4')).toBe('A4');
  });

  it('prints es-letter sheets on 8.5in by 11in with no page margin', () => {
    expect(pageSize('es-letter')).toBe('8.5in 11in');
    let margin: string | undefined;
    root.walkAtRules('page', (at: AtRule) => {
      if (at.params.trim() === 'es-letter') at.walkDecls('margin', (d) => void (margin = d.value.trim()));
    });
    expect(margin).toMatch(/^0(in|mm|px)?$/);
  });

  it.each([
    ['es-4x6', '4in 6in'],
    ['es-5x7', '5in 7in'],
    ['es-a5', '148mm 210mm'],
    ['es-a3', '297mm 420mm'],
    ['es-tabloid', '11in 17in'],
  ])('prints %s sheets on %s with no page margin', (name, size) => {
    expect(pageSize(name)).toBe(size);
    let margin: string | undefined;
    root.walkAtRules('page', (at: AtRule) => {
      if (at.params.trim() === name) at.walkDecls('margin', (d) => void (margin = d.value.trim()));
    });
    expect(margin).toMatch(/^0(in|mm|px)?$/);
  });
});
