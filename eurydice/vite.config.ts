import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";
import tailwindcss from "@tailwindcss/vite";

export default defineConfig({
  base: "/guest/",
  build: { license: { fileName: "licenses.md" } },
  plugins: [react(), tailwindcss()],
});
