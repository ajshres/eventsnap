import type { Meta, StoryObj } from "@storybook/react-vite";
import { TokenTable } from "./TokenTable";
import { baseTokens, byPrefix } from "./tokens";

const meta: Meta = { title: "Foundations/Spacing, radius and sizes", tags: ["!autodocs"], parameters: { layout: "padded" } };
export default meta;

const bar = (name: string, prop: "width" | "height") => (
  <div style={{ [prop]: `var(${name})`, ...(prop === "width" ? { height: 12 } : { width: 12 }), background: "var(--es-color-fill)", borderRadius: 2 }} />
);

export const Spacing: StoryObj = {
  render: () => <TokenTable tokens={byPrefix(baseTokens, "--es-space-")} preview={(t) => bar(t.name, "width")} />,
};

export const Radius: StoryObj = {
  render: () => (
    <TokenTable
      tokens={byPrefix(baseTokens, "--es-radius-")}
      preview={(t) => <div style={{ width: 56, height: 40, borderRadius: `var(${t.name})`, border: "2px solid var(--es-color-border-brand)" }} />}
    />
  ),
};

export const ControlSizes: StoryObj = {
  render: () => <TokenTable tokens={byPrefix(baseTokens, "--es-size-")} preview={(t) => bar(t.name, "height")} />,
};
