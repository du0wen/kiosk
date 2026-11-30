import { defineConfig } from "vite";

export default defineConfig({
  build: {
    outDir: "dist",
    emptyOutDir: true,
    target: "es2022",
  },
  server: {
    port: 5173,
    proxy: {
      "/api": "http://localhost:58671",
      "/mcp": "http://localhost:58671",
      "/healthz": "http://localhost:58671",
      "/v/": "http://localhost:58671",
    },
  },
});
