// Starts the real app, with a home of its own, and real servers.
import { type ChildProcess, spawn } from "node:child_process";
import { mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import { test as base, _electron, type ElectronApplication, type Page } from "@playwright/test";

export const bin = (name: string) => resolve("..", "bin", process.platform === "win32" ? `${name}.exe` : name);
const live = Boolean(process.env.LIVE);

interface Desk {
  /** A folder that is deleted at the end. It is the home of the app. */
  home: string;
  /** Starts the app with these servers in a project called "tea". */
  start: (servers?: Record<string, object>) => Promise<Page>;
  app: () => ElectronApplication;
  /** Says what comes now. In live mode it is on the window, and waits until somebody read it. */
  step: (words: string) => Promise<void>;
  /** The address of a teahouse that speaks over HTTP. */
  web: () => Promise<string>;
}

export const test = base.extend<Desk>({
  home: async ({}, use) => {
    const home = mkdtempSync(join(tmpdir(), "yamabiko-"));
    await use(home);
    rmSync(home, { recursive: true, force: true, maxRetries: 5 });
  },
  start: async ({ home }, use, info) => {
    let open: ElectronApplication | undefined;
    await use(async (servers) => {
      await open?.close(); // there is only one app for each home
      const project = join(home, "tea.json");
      if (servers) writeFileSync(project, JSON.stringify({ mcpServers: servers }));
      // The mock keychain is so that no test touches the one of the person.
      const app = await _electron.launch({
        args: [".", "--use-mock-keychain", ...(servers ? [project] : [])],
        env: { ...(process.env as Record<string, string>), HOME: home, USERPROFILE: home, XDG_CONFIG_HOME: join(home, ".config"), YAMABIKO_HOME: join(home, ".yamabiko") },
      });
      open = app;
      running.set(info.testId, app);
      const page = await app.firstWindow();
      page.setDefaultTimeout(live ? 12_000 : 6_000);
      page.on("pageerror", (e) => { throw e; });
      await page.getByRole("navigation").waitFor();
      return page;
    });
    await open?.close();
    running.delete(info.testId);
  },
  app: async ({}, use, info) => { await use(() => running.get(info.testId) as ElectronApplication); },
  step: async ({}, use, info) => {
    await use((words) => base.step(words, async () => {
      const page = running.get(info.testId)?.windows()[0];
      if (!live || !page) return;
      await page.evaluate((text) => {
        const old = document.getElementById("live");
        const line = old ?? document.body.appendChild(document.createElement("div"));
        line.id = "live";
        line.style.cssText = "position:fixed;left:50%;bottom:28px;transform:translateX(-50%);z-index:999;background:#ecebe8;color:#0c0c0e;font:600 15px 'Geist Variable',system-ui;padding:9px 18px;border-radius:99px;box-shadow:0 8px 30px #0009;pointer-events:none";
        line.textContent = text;
      }, words);
      await page.waitForTimeout(1300);
    }));
  },
  web: async ({}, use) => {
    const started: ChildProcess[] = [];
    await use(() => new Promise((done, fail) => {
      const port = 20_000 + Math.floor(Math.random() * 20_000);
      const child = spawn(bin("teahouse"), ["--http", `127.0.0.1:${port}`], { stdio: ["ignore", "ignore", "pipe"] });
      started.push(child);
      child.once("error", fail);
      child.stderr?.once("data", () => done(`http://127.0.0.1:${port}/mcp`));
    }));
    for (const child of started) child.kill();
  },
});

const running = new Map<string, ElectronApplication>();
export const teahouse = { teahouse: { command: bin("teahouse") } };
export const pick = (page: Page, name: string) => page.getByRole("region", { name: "Explorer" }).getByRole("listitem").getByRole("button", { name, exact: true }).click();
export const connect = async (page: Page, name = "teahouse") => {
  await page.getByRole("navigation").getByRole("listitem").filter({ hasText: name }).getByRole("button").first().click();
  await page.getByRole("region", { name: "Explorer" }).getByRole("button", { name: "Connect", exact: true }).click();
};
