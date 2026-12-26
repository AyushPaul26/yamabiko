// Films the README: the real app, between a real client and a real server. npm run shots
import { spawn, spawnSync } from "node:child_process";
import { mkdirSync } from "node:fs";
import { join } from "node:path";
import { expect, type Locator, type Page } from "@playwright/test";
import { bin, connect, test } from "./desk";

for (const theme of ["dark", "light"] as const) {
  test(`film, ${theme}`, async ({ home, start, web }) => {
    test.setTimeout(60_000);
    const page = await start({ teahouse: { url: await web() } });
    await page.setViewportSize({ width: 1120, height: 660 });
    await page.keyboard.press("ControlOrMeta+K");
    await page.getByPlaceholder("Go to anything").fill(theme);
    await page.getByRole("option", { name: theme === "dark" ? "Dark" : "Light", exact: true }).click();
    await connect(page); // to ask it all again at the end
    await expect(page.getByRole("heading", { name: "Teahouse" })).toBeVisible();
    await page.mouse.move(760, 420);
    await page.waitForTimeout(400);
    const film = await camera(page, join(home, "film"));

    await film.say("Something goes wrong between a client and your server");
    await film.stay(1800);
    await film.click(page.getByRole("button", { name: "Listen to another client" }));
    const configuration = page.getByRole("dialog").getByLabel("Configuration");
    await expect(configuration).toContainText("http://127.0.0.1:");
    const { mcpServers } = JSON.parse((await configuration.textContent()) ?? "") as { mcpServers: { teahouse: { url: string } } };
    await film.say("Give the client this address instead");
    await film.stay(2200);
    await film.click(page.getByRole("dialog").getByRole("button", { name: "Copy", exact: true }));

    await film.say("Every word is here, while they talk");
    await film.stay(700);
    for (const [tool, args] of [["search_menu", '{"kind":"roasted"}'], ["place_order", '{"items":[{"tea":"Hojicha","cups":2}]}'], ["smash_cups", "{}"]] as const) {
      const client = spawn(bin("yamabiko"), ["call", tool, args, "--", mcpServers.teahouse.url], { stdio: "ignore" });
      await new Promise((left) => client.once("exit", left));
      await expect(page.getByRole("button", { name: new RegExp(`tools/call.*${tool}`) }).last()).toBeVisible();
      await film.stay(900);
    }
    await expect(page.getByText("Copied", { exact: true })).toHaveCount(0);
    await film.say("This one failed. Here is all of it");
    await film.click(page.getByRole("button", { name: /tools\/call.*smash_cups/ }).last());
    await film.stay(2600);

    await film.say("Ask it all again. That is a test");
    await film.click(page.getByRole("button", { name: "Check", exact: true }));
    await expect(page.getByRole("status").filter({ hasText: "different" })).toBeVisible();
    await film.say("One answer changed");
    await film.stay(4200);

    const made = spawnSync("go", ["run", "./tools/film", join(home, "film"), join("docs", "assets", `film-${theme}.gif`)], { cwd: "..", encoding: "utf8" });
    expect(made.stderr + made.stdout, "the film").toBe("");
  });
}

/** Takes pictures of a page, with a hand that moves and a line that says what happens. */
async function camera(page: Page, folder: string) {
  mkdirSync(folder);
  let taken = 0;
  let hand = { x: 760, y: 420 };
  await page.evaluate(() => {
    const add = (id: string, css: string) => { const e = document.body.appendChild(document.createElement("div")); e.id = id; e.style.cssText = `position:fixed;z-index:999;pointer-events:none;${css}`; return e; };
    add("film-line", "left:50%;bottom:22px;transform:translateX(-50%);background:#15171b;color:#ecedef;border:1px solid #ffffff2e;font:600 17px 'Geist Variable',system-ui;padding:10px 20px;border-radius:99px;white-space:nowrap");
    add("film-hand", "width:20px;height:24px").innerHTML = '<svg viewBox="0 0 20 24" width="20" height="24"><path d="M2 2v17l4.6-4 2.9 6.6 3-1.300-2.900-6.500h6.100z" fill="#0a0a0b" stroke="#fff" stroke-width="1.500"/></svg>';
  });
  const move = (x: number, y: number) => page.evaluate(([l, t]) => { const h = document.getElementById("film-hand"); if (h) { h.style.left = `${l}px`; h.style.top = `${t}px`; } }, [x, y] as const);
  const stay = async (ms: number) => { await page.screenshot({ path: join(folder, `${String(taken++).padStart(3, "0")}-${ms}.png`) }); };
  await move(hand.x, hand.y);
  return {
    stay,
    say: (words: string) => page.evaluate((text) => { const l = document.getElementById("film-line"); if (l) l.textContent = text; }, words),
    click: async (what: Locator) => {
      const box = await what.boundingBox();
      if (!box) throw new Error("There is nothing to click");
      const to = { x: box.x + Math.min(box.width / 2, 160), y: box.y + box.height / 2 };
      for (let i = 1; i <= 8; i++) {
        const far = 1 - (1 - i / 8) ** 3; // fast, and then slow, as a hand does
        await move(hand.x + (to.x - hand.x) * far, hand.y + (to.y - hand.y) * far);
        await stay(50);
      }
      hand = to;
      await stay(250);
      await what.click();
      await page.waitForTimeout(250);
    },
  };
}
