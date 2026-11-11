import type { ReactNode } from "react";
import type { Token } from "./tokens";

type Props = { tokens: Token[]; preview: (t: Token) => ReactNode };

/** Storybook-only helper: name, value and a live preview for each token. */
export function TokenTable({ tokens, preview }: Props) {
  return (
    <table style={{ borderCollapse: "collapse", width: "100%", minWidth: 560, fontSize: 14 }}>
      <thead>
        <tr style={{ textAlign: "left", color: "var(--es-color-text-muted)" }}>
          <th style={cell}>Preview</th>
          <th style={cell}>Token</th>
          <th style={cell}>Value</th>
        </tr>
      </thead>
      <tbody>
        {tokens.map((t) => (
          <tr key={t.name} style={{ borderTop: "1px solid var(--es-color-border-subtle)" }}>
            <td style={cell}>{preview(t)}</td>
            <td style={{ ...cell, fontFamily: "var(--es-font-code)" }}>{t.name}</td>
            <td style={{ ...cell, fontFamily: "var(--es-font-code)", color: "var(--es-color-text-muted)" }}>{t.value}</td>
          </tr>
        ))}
      </tbody>
    </table>
  );
}

const cell = { padding: "10px 12px", verticalAlign: "middle" } as const;
export const swatch = (name: string) => (
  <div style={{ width: 64, height: 36, borderRadius: 8, background: `var(${name})`, border: "1px solid var(--es-color-border-subtle)" }} />
);
