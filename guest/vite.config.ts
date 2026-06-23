import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";
import tailwindcss from "@tailwindcss/vite";

// The guest bundle is served by the Go backend: the SPA shell responds at
// /s/{token} and its hashed assets live under /guest/, embedded via go:embed
// from internal/guestweb/dist.
export default defineConfig({
  base: "/guest/",
  plugins: [react(), tailwindcss()],
  build: {
    outDir: "../internal/guestweb/dist",
    emptyOutDir: true,
  },
});
