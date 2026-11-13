import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";
import { copyFileSync } from "node:fs";
import { breakpointPlugins } from "./src/postcss";

const breakpointsFile = "src/styles/breakpoints.css";

// Library build. Apps consume dist/ only, so building an app never compiles or changes this package's source.
export default defineConfig({
  plugins: [
    react(),
    { name: "ship-breakpoints", closeBundle: () => copyFileSync(breakpointsFile, "dist/breakpoints.css") },
  ],
  css: { postcss: { plugins: breakpointPlugins() } },
  build: {
    outDir: "dist",
    emptyOutDir: false,
    cssCodeSplit: false,
    lib: {
      entry: { index: "src/index.ts", postcss: "src/postcss.ts" },
      formats: ["es"],
      fileName: (_format, entryName) => `${entryName}.js`,
      cssFileName: "styles",
    },
    rollupOptions: {
      external: ["react", "react-dom", "react/jsx-runtime", "postcss", "postcss-custom-media", "node:fs", "node:path", "node:url"],
    },
  },
});
