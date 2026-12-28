import { defineConfig, devices } from "@playwright/test";

export default defineConfig({
  testDir: "./e2e",
  webServer: {
    command: "npm run dev",
    port: 9245,
    reuseExistingServer: !process.env.CI,
    timeout: 30_000,
  },
  use: { baseURL: "http://127.0.0.1:9245" },
  projects: [{ name: "chromium", use: { ...devices["Desktop Chrome"] } }],
});
