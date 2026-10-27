import { expect, test, type Page } from "@playwright/test";

// The UI is a Wails desktop app: in a plain browser there is no native IPC
// endpoint, so every binding call would reject and surface as an uncaught page
// error. Answer the runtime transport with an empty result instead — the app
// treats that as "no active session" and renders its idle state.
async function withoutNativeIpc(page: Page) {
  await page.route("**/wails/runtime", (route) =>
    route.fulfill({
      status: 200,
      contentType: "application/json",
      body: "{}",
    }),
  );
}

test("main shell renders", async ({ page }) => {
  await withoutNativeIpc(page);
  const errors: string[] = [];
  page.on("pageerror", (e) => errors.push(String(e)));
  await page.goto("/");
  await expect(page.getByText("Karaoke")).toBeVisible();
  expect(errors).toEqual([]);
});

test("play window mounts without crashing", async ({ page }) => {
  await withoutNativeIpc(page);
  const errors: string[] = [];
  page.on("pageerror", (e) => errors.push(String(e)));
  await page.goto("/play");
  await expect(page.locator("body")).not.toBeEmpty();
  expect(errors).toEqual([]);
});

test("dev scoreboard ranks the top three singers", async ({ page }) => {
  await withoutNativeIpc(page);
  await page.goto("/play");
  await page.getByRole("button", { name: "Board" }).click();

  await expect(
    page.getByRole("heading", { name: "Leaderboard" }),
  ).toBeVisible();

  const rows = await page.locator("ol li").allTextContents();
  expect(rows).toHaveLength(3);
  expect(rows[0]).toContain("Bob");
  expect(rows[1]).toContain("Ana");
  expect(rows[2]).toContain("Dev Singer");
});
