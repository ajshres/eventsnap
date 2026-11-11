import type { CSSProperties } from "react";
import type { Meta, StoryObj } from "@storybook/react-vite";
import { TokenTable } from "./TokenTable";
import { byPrefix, semanticTokens } from "./tokens";

// Mirrors the ratio presets in base-tokens.css (--es-ratio-*).
const ratios = {
  "Minor Second (1.067)": 1.067,
  "Major Second (1.125)": 1.125,
  "Minor Third (1.2)": 1.2,
  "Major Third (1.25)": 1.25,
  "Perfect Fourth (1.333)": 1.333,
  "Augmented Fourth (1.414)": 1.414,
  "Perfect Fifth (1.5)": 1.5,
  "Golden Ratio (1.618)": 1.618,
} as const;
type RatioName = keyof typeof ratios;

type ScaleArgs = { baseSize: number; ratio: RatioName; sample: string };

const steps = [
  { token: "--es-font-size-1000", step: 5, role: "display" },
  { token: "--es-font-size-900", step: 4, role: "h1" },
  { token: "--es-font-size-800", step: 3, role: "h2" },
  { token: "--es-font-size-700", step: 2, role: "h3" },
  { token: "--es-font-size-600", step: 1, role: "h4, body-lg, touch controls" },
  { token: "--es-font-size-500", step: 0, role: "h5, body, controls (base)" },
  { token: "--es-font-size-400", step: -1, role: "h6, body-sm, label, overline" },
  { token: "--es-font-size-300", step: -2, role: "caption" },
];

const roles = [
  { role: "display", label: "Display" },
  { role: "h1", label: "Heading 1" },
  { role: "h2", label: "Heading 2" },
  { role: "h3", label: "Heading 3" },
  { role: "h4", label: "Heading 4" },
  { role: "h5", label: "Heading 5" },
  { role: "h6", label: "Heading 6" },
];

/** Sets the scale's two inputs on a [data-type-scale] element, so every step and role below recomputes. */
function scaleStyle({ baseSize, ratio }: ScaleArgs): CSSProperties {
  return {
    "--es-font-size-base": `${baseSize / 16}rem`,
    "--es-font-scale-ratio": String(ratios[ratio]),
  } as CSSProperties;
}

const mono: CSSProperties = { fontFamily: "var(--es-font-code)", fontSize: 13, color: "var(--es-color-text-muted)", whiteSpace: "nowrap" };
const row: CSSProperties = { display: "grid", gridTemplateColumns: "190px 120px 1fr", gap: 16, alignItems: "baseline", padding: "12px 0", borderTop: "1px solid var(--es-color-border-subtle)" };

const meta: Meta<ScaleArgs> = {
  title: "Foundations/Typography",
  tags: ["!autodocs"],
  parameters: { layout: "padded" },
  args: { baseSize: 16, ratio: "Minor Third (1.2)", sample: "Share your photos from the day" },
  argTypes: {
    baseSize: { name: "Base size (px)", control: { type: "range", min: 12, max: 24, step: 1 } },
    ratio: { name: "Scale ratio", control: "select", options: Object.keys(ratios) },
    sample: { name: "Preview text", control: "text" },
  },
};
export default meta;
type Story = StoryObj<ScaleArgs>;

/**
 * The type scale, like typescale.com. Every size is base × ratio^step, computed in CSS.
 * Try other bases and ratios with the controls. To ship one, change --es-font-size-base and
 * --es-font-scale-ratio in base-tokens.css.
 */
export const Scale: Story = {
  render: (args) => {
    const r = ratios[args.ratio];
    return (
      <div data-type-scale style={scaleStyle(args)}>
        <p style={{ ...mono, margin: "0 0 8px" }}>
          base {args.baseSize}px · ratio {r}
        </p>
        {steps.map(({ token, step, role }) => {
          const px = args.baseSize * Math.pow(r, step);
          return (
            <div key={token} style={row}>
              <div style={mono}>
                <div>{token}</div>
                <div>{role}</div>
              </div>
              <div style={mono}>
                {(px / 16).toFixed(3)}rem / {px.toFixed(2)}px
              </div>
              <div style={{ fontSize: `var(${token})`, lineHeight: 1.2, fontFamily: step >= 2 ? "var(--es-font-display)" : "var(--es-font-body)", overflowWrap: "anywhere" }}>
                {args.sample}
              </div>
            </div>
          );
        })}
      </div>
    );
  },
};

/** h1 to h6 and display, each using its role's size, line height, weight and font. */
export const Headings: Story = {
  render: (args) => (
    <div data-type-scale style={{ ...scaleStyle(args), display: "flex", flexDirection: "column", gap: 4 }}>
      {roles.map(({ role, label }) => (
        <div key={role} style={row}>
          <span style={mono}>{label}</span>
          <span style={mono}>--es-type-{role}-*</span>
          <div
            style={{
              fontFamily: `var(--es-type-${role}-family)`,
              fontSize: `var(--es-type-${role}-size)`,
              fontWeight: `var(--es-type-${role}-weight)` as CSSProperties["fontWeight"],
              lineHeight: `var(--es-type-${role}-line-height)`,
              color: "var(--es-color-text-primary)",
            }}
          >
            {args.sample}
          </div>
        </div>
      ))}
    </div>
  ),
};

/** Running and UI text roles. */
export const BodyAndUi: Story = {
  name: "Body and UI text",
  render: (args) => {
    const items: Array<{ label: string; style: CSSProperties }> = [
      { label: "body-lg", style: { fontSize: "var(--es-type-body-lg-size)", lineHeight: "var(--es-type-body-lg-line-height)" } },
      { label: "body", style: { fontSize: "var(--es-type-body-size)", lineHeight: "var(--es-type-body-line-height)" } },
      { label: "body-sm", style: { fontSize: "var(--es-type-body-sm-size)", lineHeight: "var(--es-type-body-sm-line-height)" } },
      { label: "caption", style: { fontSize: "var(--es-type-caption-size)", lineHeight: "var(--es-type-caption-line-height)" } },
      { label: "label", style: { fontSize: "var(--es-type-label-size)", fontWeight: "var(--es-type-label-weight)" as CSSProperties["fontWeight"] } },
      {
        label: "overline",
        style: { fontSize: "var(--es-type-overline-size)", letterSpacing: "var(--es-type-overline-tracking)", textTransform: "uppercase", color: "var(--es-color-text-muted)" },
      },
    ];
    return (
      <div data-type-scale style={scaleStyle(args)}>
        {items.map(({ label, style }) => (
          <div key={label} style={row}>
            <span style={mono}>{label}</span>
            <span style={mono}>--es-type-{label}-*</span>
            <div style={style}>{args.sample}. Guests scan the QR code and upload straight from their phone.</div>
          </div>
        ))}
      </div>
    );
  },
};

export const FontFamilies: Story = {
  argTypes: { baseSize: { table: { disable: true } }, ratio: { table: { disable: true } } },
  render: (args) => (
    <TokenTable
      tokens={byPrefix(semanticTokens, "--es-font-")}
      preview={(t) => <span style={{ fontFamily: `var(${t.name})`, fontSize: 20 }}>{args.sample}</span>}
    />
  ),
};
