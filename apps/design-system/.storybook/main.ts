import type { StorybookConfig } from "@storybook/react-vite";

const config: StorybookConfig = {
  stories: ["../src/**/*.mdx", "../src/**/*.stories.@(ts|tsx)"],
  addons: ["@storybook/addon-docs", "@storybook/addon-a11y"],
  framework: { name: "@storybook/react-vite", options: {} },
  // vite.config.ts is set up for the library build; Storybook builds an app, so drop the library settings.
  viteFinal: async (config) => {
    if (config.build) {
      delete config.build.lib;
      delete config.build.rollupOptions;
      config.build.outDir = undefined;
    }
    return config;
  },
};
export default config;
