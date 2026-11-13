import type { Preview } from "@storybook/react-vite";
import "../src/styles/index.css";

const preview: Preview = {
  globalTypes: {
    theme: {
      description: "Colour theme",
      toolbar: {
        title: "Theme",
        icon: "paintbrush",
        items: [
          { value: "light", title: "Light" },
          { value: "venue", title: "Venue (dark wall)" },
        ],
        dynamicTitle: true,
      },
    },
  },
  initialGlobals: { theme: "light" },
  decorators: [
    (Story, context) => {
      document.documentElement.setAttribute("data-theme", context.globals.theme ?? "light");
      return Story();
    },
  ],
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
