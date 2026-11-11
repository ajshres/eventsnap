import type { Meta, StoryObj } from "@storybook/react-vite";
import { TokenTable, swatch } from "./TokenTable";
import { baseColours, byPrefix, semanticTokens } from "./tokens";

const meta: Meta = {
  title: "Foundations/Colors",
  tags: ["!autodocs"],
  parameters: { layout: "padded" },
};
export default meta;

/** What each colour is for. Components use only these. Re-theme by overriding them in theme.css. */
export const Semantic: StoryObj = {
  render: () => <TokenTable tokens={byPrefix(semanticTokens, "--es-color-")} preview={(t) => swatch(t.name)} />,
};

/** The raw palette from the prototype. Semantic tokens point at these; components never use them directly. */
export const Base: StoryObj = {
  render: () => <TokenTable tokens={baseColours} preview={(t) => swatch(t.name)} />,
};
