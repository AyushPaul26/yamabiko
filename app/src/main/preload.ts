import { contextBridge, ipcRenderer } from "electron";
import type { Bridge } from "../types";

let keys = 0;
const EVENTS = new Set(["entry", "changed", "gone", "ask", "answered", "tape", "command", "stopped"]);
const invoke = async (name: string, ...args: unknown[]) => {
  const said = (await ipcRenderer.invoke(name, ...args)) as { result?: unknown; error?: string };
  if (said.error !== undefined) throw new Error(said.error);
  return said.result as never;
};

const given = (name: string) => process.argv.find((a) => a.startsWith(`--yamabiko-${name}=`))?.slice(name.length + 12) ?? "";
const bridge: Bridge = {
  platform: process.platform,
  version: given("version"),
  open: given("open"),
  call(method, params) {
    const key = ++keys;
    const request = new Promise<number>((done) => ipcRenderer.once(`request:${key}`, (_, id: number) => done(id)));
    return { request, answer: invoke("call", key, method, params) };
  },
  on(event, listener) {
    if (!EVENTS.has(event)) throw new Error(`There is no ${event}`);
    const on = (_: unknown, ...data: unknown[]) => listener(data[0] as never);
    ipcRenderer.on(event, on);
    return () => ipcRenderer.off(event, on);
  },
  cancel: (request) => invoke("cancel", request),
  pickProject: () => invoke("pickProject"),
  createProject: () => invoke("createProject"),
  pickTape: () => invoke("pickTape"),
  placeForTape: (name) => invoke("placeForTape", name),
  link: (url) => invoke("link", url),
  copy: (text) => invoke("copy", text),
  variables: (path) => invoke("variables", path),
  setVariable: (path, name, value) => invoke("setVariable", path, name, value),
};
contextBridge.exposeInMainWorld("yamabiko", bridge);
