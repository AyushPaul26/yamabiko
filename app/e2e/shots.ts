// Draws the pictures of the README, from the teahouse. npm run shots
import { spawnSync } from "node:child_process";
import { readFileSync } from "node:fs";
import { join } from "node:path";
import { expect } from "@playwright/test";
import { bin, connect, pick, teahouse, test } from "./desk";

for (const theme of ["dark", "light"] as const) {
  test(theme, async ({ home, start }) => {
    const page = await start({ ...teahouse, "teahouse-noisy": { command: bin("teahouse"), args: ["--noisy"] }, weather: { url: "https://example.com/mcp" } });
    await page.setViewportSize({ width: 1360, height: 850 });
    const save = async (name: string) => {
      await page.mouse.move(700, 420);
      await page.evaluate(() => (document.activeElement as HTMLElement | null)?.blur());
      await page.waitForTimeout(250);
      await page.screenshot({ path: join("..", "docs", "assets", `${name}-${theme}.png`) });
    };
    await page.keyboard.press("ControlOrMeta+K");
    await page.getByPlaceholder("Go to anything").fill(theme);
    await page.getByRole("option", { name: theme === "dark" ? "Dark" : "Light", exact: true }).click();
    await expect(page.locator("body")).toHaveCSS("background-color", theme === "dark" ? "rgb(12, 12, 14)" : "rgb(255, 255, 255)");
    await connect(page);
    await pick(page, "place_order");
    await page.getByLabel("items[0].tea").fill("Hojicha");
    await page.getByLabel("note").fill("No sugar, please");
    await page.getByRole("button", { name: /^Call/ }).click();
    await expect(page.getByRole("region", { name: "Answer" })).toContainText("in the kitchen");
    await pick(page, "search_menu");
    await page.getByLabel("kind").selectOption({ label: "green" });
    await page.getByRole("button", { name: /^Call/ }).click();
    await expect(page.getByRole("region", { name: "Answer" })).toContainText("Gyokuro");
    await save("call");

    await pick(page, "reserve_table");
    await page.getByLabel("people").fill("2");
    await page.getByRole("button", { name: /^Call/ }).click();
    await page.getByRole("dialog").getByLabel("name").fill("Lafcadio");
    await save("ask");
    await page.getByRole("dialog").getByRole("button", { name: "Answer" }).click();

    const env = { ...process.env, YAMABIKO_HOME: join(home, ".yamabiko") };
    spawnSync(bin("yamabiko"), ["call", "search_menu", '{"kind":"roasted"}', "--", bin("yamabiko"), "listen", "--name", "claude", "--", bin("teahouse")], { env });
    await page.bringToFront();
    await page.getByRole("region", { name: "Tapes" }).getByRole("button", { name: /^claude/ }).click({ timeout: 15_000 });
    await page.getByRole("button", { name: "Check", exact: true }).click();
    await expect(page.getByRole("status")).toContainText("1 the same");
    await save("tape");
  });
}

// What does not take an SVG: the systems, and the card of a link.
test("icons", async ({ start }) => {
  const page = await start();
  const assets = join("..", "docs", "assets");
  for (const [from, to, width, height] of [["icon", join(assets, "icon.png"), 512, 512], ["social", join(assets, "social.png"), 1280, 640], ["app", "icon.png", 1024, 1024]] as const) {
    await page.setViewportSize({ width, height });
    await page.goto(`data:text/html;base64,${Buffer.from(`<style>html,body{margin:0;background:transparent}svg{display:block;width:100vw;height:100vh}</style>${readFileSync(join(assets, `${from}.svg`), "utf8")}`).toString("base64")}`);
    await page.screenshot({ path: to, omitBackground: true });
  }
});
