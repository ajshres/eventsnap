import type { Preview } from "@storybook/react-vite";
import "../src/styles/index.css";

const preview: Preview = {
  tags: ["autodocs"],
  parameters: {
    layout: "centered",
    backgrounds: { disable: true },
    controls: { expanded: true, sort: "requiredFirst" },
    a11y: { test: "error" },
    options: { storySort: { order: ["Foundations", "Atoms", "Molecules", "Organisms", "Templates"] } },
  },
};
export default preview;
