import { app, Menu, type MenuItemConstructorOptions } from "electron";

/** The menu. Everything in it is a command, and the page decides what it means. */
export function menu(send: (command: string) => void, link: (url: string) => void) {
  const item = (label: string, command: string, accelerator?: string): MenuItemConstructorOptions => ({ label, accelerator, click: () => send(command) });
  const line: MenuItemConstructorOptions = { type: "separator" };
  const mac = process.platform === "darwin";
  Menu.setApplicationMenu(Menu.buildFromTemplate([
    ...(mac ? [{ label: app.name, submenu: [{ role: "about" }, line, { role: "hide" }, { role: "hideOthers" }, { role: "unhide" }, line, { role: "quit" }] } satisfies MenuItemConstructorOptions] : []),
    { label: "File", submenu: [
      item("Go to Anything…", "palette", "CmdOrCtrl+K"), line,
      item("New Project…", "newProject"), item("Open Project…", "openProject", "CmdOrCtrl+O"), item("Open Tape…", "openTape"), line,
      item("Add Server…", "addServer", "CmdOrCtrl+N"), item("Save Tape…", "saveTape", "CmdOrCtrl+S"), line,
      item("Close Tab", "closeTab", "CmdOrCtrl+W"), ...(mac ? [] : [line, { role: "quit" as const }]),
    ] },
    { role: "editMenu" },
    { label: "Run", submenu: [item("Send", "send", "CmdOrCtrl+Enter"), item("Stop", "stop", "CmdOrCtrl+."), line, item("Connect or Disconnect", "connect", "CmdOrCtrl+Shift+C"), item("Ask for Everything Again", "refresh", "CmdOrCtrl+R"), item("Listen to Another Client…", "listen", "CmdOrCtrl+L")] },
    { label: "View", submenu: [
      item("Console", "console", "CmdOrCtrl+J"), line, item("Dark", "theme:dark"), item("Light", "theme:light"), item("As the System", "theme:system"), line,
      { role: "resetZoom" }, { role: "zoomIn" }, { role: "zoomOut" }, { role: "togglefullscreen" }, ...(app.isPackaged ? [] : [{ role: "toggleDevTools" as const }]),
    ] },
    { role: "windowMenu" },
    { role: "help", submenu: [{ label: "Yamabiko on GitHub", click: () => link("https://github.com/Joaopedroaquino/yamabiko") }] },
  ]));
}
