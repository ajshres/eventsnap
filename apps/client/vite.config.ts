/// <reference types="vitest/config" />
import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";
import { readFileSync } from "node:fs";
import { createRequire } from "node:module";
import postcss from "postcss";
import customMedia from "postcss-custom-media";

// Named breakpoints (ADR 0005): postcss-custom-media only sees definitions in the same file,
// so prepend the design system's shared ones to every stylesheet.
const breakpoints = readFileSync(createRequire(import.meta.url).resolve("@eventsnap/design-system/breakpoints.css"), "utf8");
const globalBreakpoints = {
  postcssPlugin: "es-global-breakpoints",
  Once(root: postcss.Root) {
    root.prepend(postcss.parse(breakpoints).nodes);
  },
};

// In Docker the API is reachable as http://api:8080; outside Docker use http://localhost:8080.
const target = process.env.API_PROXY_TARGET ?? "http://localhost:8080";

export default defineConfig({
  plugins: [react()],
  css: { postcss: { plugins: [globalBreakpoints, customMedia()] } },
  server: {
    host: true,
    port: 5173,
    strictPort: true,
    proxy: { "/api": { target, changeOrigin: true } },
    watch: { usePolling: true }, // reliable file watching on Docker bind mounts
  },
  test: { environment: "jsdom", setupFiles: ["./src/test-setup.ts"] },
});
