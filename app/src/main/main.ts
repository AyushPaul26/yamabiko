import { execFile } from "node:child_process";
import { join, normalize, resolve, sep } from "node:path";
import { pathToFileURL } from "node:url";
import { app, BrowserWindow, clipboard, dialog, ipcMain, type IpcMainInvokeEvent, net, protocol, shell } from "electron";
import type { Events } from "../types";
import { Engine } from "./engine";
import { menu } from "./menu";
import * as variables from "./variables";

const METHODS = new Set([
  "hello", "openProject", "newProject", "forget", "saveServer", "removeServer", "connect", "disconnect", "list", "request", "reply",
  "listen", "stopListening", "tapes", "openTape", "closeTape", "deleteTape", "saveTape", "check",
]);
const HOME = "yamabiko://app/";

if (process.env.YAMABIKO_HOME) app.setPath("userData", join(process.env.YAMABIKO_HOME, "app"));
app.setAboutPanelOptions({ applicationName: "Yamabiko", copyright: "Apache 2.0. The Yamabiko contributors" });
protocol.registerSchemesAsPrivileged([{ scheme: "yamabiko", privileges: { standard: true, secure: true, supportFetchAPI: true } }]);
if (!app.requestSingleInstanceLock()) app.quit();

let window: BrowserWindow | null = null;
const send = <E extends keyof Events>(event: E, data: Events[E]) => {
  if (window && !window.isDestroyed()) window.webContents.send(event, data);
};

/** A project that somebody wrote after the name of the app. */
const projectIn = (args: string[], from: string) => { const found = args.slice(1).find((a) => a.endsWith(".json")); return found ? resolve(from, found) : ""; };
app.on("second-instance", (_, args, from) => {
  window?.restore();
  window?.focus();
  const project = projectIn(args, from);
  if (project) send("command", `open:${project}`);
});

/** An app opened from the Finder does not get the PATH of the person, and would not find npx or uvx. */
function shellPath(): Promise<string> {
  const now = process.env.PATH ?? "";
  if (process.platform === "win32") return Promise.resolve(now);
  return new Promise((done) => {
    execFile(process.env.SHELL ?? "/bin/sh", ["-ilc", 'printf "<yamabiko>%s</yamabiko>" "$PATH"'], { timeout: 5000 }, (_, out) => {
      done(/<yamabiko>(.*)<\/yamabiko>/s.exec(String(out))?.[1] ?? now);
    });
  });
}

/** Opens a page in the browser of the person. A server can choose the address, so nothing else is opened. */
function link(url: string) {
  if (/^https?:$/.test(new URL(url).protocol)) void shell.openExternal(url);
}

async function start() {
  const pages = join(__dirname, "renderer");
  protocol.handle("yamabiko", (request) => {
    const file = normalize(join(pages, decodeURIComponent(new URL(request.url).pathname)));
    if (file !== pages + sep && !file.startsWith(pages + sep)) return new Response(null, { status: 404 });
    return net.fetch(pathToFileURL(file === pages + sep ? join(pages, "index.html") : file).href);
  });

  const bin = app.isPackaged ? join(process.resourcesPath, "bin") : join(__dirname, "..", "..", "bin");
  const binary = join(bin, process.platform === "win32" ? "yamabiko.exe" : "yamabiko");
  const engine = new Engine(binary, { ...process.env, PATH: await shellPath() }, variables.read, (name, data) => {
    if (name === "browse") link((data as { url: string }).url);
    else send(name as keyof Events, data as never);
  });

  const handle = (name: string, answer: (event: IpcMainInvokeEvent, ...args: never[]) => unknown) =>
    ipcMain.handle(name, async (event, ...args) => {
      if (!event.senderFrame?.url.startsWith(HOME)) throw new Error("Nobody else can ask");
      // An error that crosses to the page gets a prefix. An object does not.
      try {
        return { result: await answer(event, ...(args as never[])) };
      } catch (error) {
        return { error: error instanceof Error ? error.message : String(error) };
      }
    });
  handle("call", async (event, key: number, method: string, params: object) => {
    if (!METHODS.has(method)) throw new Error(`There is no ${method}`);
    const { request, answer } = engine.call(method, params);
    event.sender.send(`request:${key}`, request);
    return answer;
  });
  handle("cancel", (_, request: number) => void engine.call("cancel", { request }).answer.catch(() => {}));

  const open = async (title: string, extensions: string[]) => {
    const picked = window && (await dialog.showOpenDialog(window, { title, properties: ["openFile", "showHiddenFiles"], filters: [{ name: title, extensions }] }));
    return picked?.filePaths[0] ?? null;
  };
  handle("pickProject", () => open("A file with mcpServers", ["json"]));
  handle("pickTape", () => open("A tape", ["jsonl"]));
  const save = async (options: Electron.SaveDialogOptions) => (window && (await dialog.showSaveDialog(window, options)).filePath) || null;
  handle("createProject", () => save({ title: "Where the project goes", defaultPath: "mcp.json", properties: ["showHiddenFiles", "createDirectory"] }));
  handle("placeForTape", (_, name: string) => save({ title: "Where the tape goes", defaultPath: `${name.replace(/[^\p{L}\p{N}._-]+/gu, "-")}.jsonl` }));
  handle("link", (_, url: string) => link(url));
  handle("copy", (_, text: string) => clipboard.writeText(text));
  handle("variables", (_, path: string) => Object.keys(variables.read()[path] ?? {}).sort());
  handle("setVariable", async (_, path: string, name: string, value: string | null) => {
    variables.set(path, name, value);
    await engine.call("variables", variables.read()).answer;
  });

  let stopped = false;
  app.on("before-quit", (event) => {
    if (stopped) return;
    event.preventDefault();
    void engine.stop().then(() => { stopped = true; app.quit(); });
  });
  app.on("window-all-closed", () => app.quit());
  menu((command) => send("command", command), link);

  window = new BrowserWindow({
    width: 1440, height: 900, minWidth: 940, minHeight: 600, show: false, backgroundColor: "#0c0c0e",
    ...(process.platform === "darwin" ? { titleBarStyle: "hiddenInset" as const, trafficLightPosition: { x: 16, y: 15 } } : {}),
    webPreferences: { preload: join(__dirname, "preload.cjs"), sandbox: true, contextIsolation: true, nodeIntegration: false, additionalArguments: [`--yamabiko-version=${app.getVersion()}`, `--yamabiko-open=${projectIn(process.argv, process.cwd())}`] },
  });
  window.webContents.setWindowOpenHandler(() => ({ action: "deny" }));
  window.webContents.on("will-navigate", (event) => event.preventDefault());
  window.webContents.session.setPermissionRequestHandler((_, __, answer) => answer(false));
  window.once("ready-to-show", () => window?.show());
  await window.loadURL(HOME);
}

void app.whenReady().then(start);
