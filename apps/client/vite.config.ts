/// <reference types="vitest/config" />
import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";

// In Docker the API is reachable as http://api:8080; outside Docker use http://localhost:8080.
const target = process.env.API_PROXY_TARGET ?? "http://localhost:8080";

export default defineConfig({
  plugins: [react()],
  server: {
    host: true,
    port: 5173,
    strictPort: true,
    proxy: { "/api": { target, changeOrigin: true } },
    watch: { usePolling: true }, // reliable file watching on Docker bind mounts
  },
  test: { environment: "jsdom", setupFiles: ["./src/test-setup.ts"] },
});
