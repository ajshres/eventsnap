import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";
import { copyFileSync, readFileSync } from "node:fs";
import postcss from "postcss";
import customMedia from "postcss-custom-media";

const breakpointsFile = "src/styles/breakpoints.css";

// postcss-custom-media only sees definitions in the same file, so prepend the shared ones to every stylesheet.
const globalBreakpoints = {
  postcssPlugin: "es-global-breakpoints",
  Once(root: postcss.Root) {
    root.prepend(postcss.parse(readFileSync(breakpointsFile, "utf8")).nodes);
  },
};

// Library build. Apps consume dist/ only, so building an app never compiles or changes this package's source.
export default defineConfig({
  plugins: [
    react(),
    { name: "ship-breakpoints", closeBundle: () => copyFileSync(breakpointsFile, "dist/breakpoints.css") },
  ],
  css: { postcss: { plugins: [globalBreakpoints, customMedia()] } },
  build: {
    outDir: "dist",
    emptyOutDir: false,
    cssCodeSplit: false,
    lib: {
      entry: "src/index.ts",
      formats: ["es"],
      fileName: () => "index.js",
      cssFileName: "styles",
    },
    rollupOptions: {
      external: ["react", "react-dom", "react/jsx-runtime"],
    },
  },
});
