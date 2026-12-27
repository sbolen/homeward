import { mkdirSync, writeFileSync } from "node:fs";
import { defineConfig, type Plugin } from "vite";
import react from "@vitejs/plugin-react";

// Keep web/dist present in fresh clones so `go build ./...` and `go test ./...`
// work before the frontend has been built. The Go embed ignores this file.
function keepDistDir(): Plugin {
  return {
    name: "homeward-keep-dist-dir",
    closeBundle() {
      mkdirSync("dist", { recursive: true });
      writeFileSync("dist/.gitkeep", "");
    },
  };
}

// During development the React app runs on :5173 and proxies /api to the Go
// server on :8787. The Origin header is removed on the proxied request because
// the Go API rejects cross-origin mutations (its CSRF guard).
export default defineConfig({
  plugins: [react(), keepDistDir()],
  server: {
    port: 5173,
    proxy: {
      "/api": {
        target: "http://127.0.0.1:8787",
        changeOrigin: true,
        configure(proxy) {
          proxy.on("proxyReq", (proxyReq) => {
            proxyReq.removeHeader("origin");
          });
        },
      },
    },
  },
  build: {
    outDir: "dist",
    emptyOutDir: true,
  },
});
