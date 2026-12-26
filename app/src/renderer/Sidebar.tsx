import { FileAudio, FolderOpen, MoreHorizontal, Pencil, Plus, Trash2, X } from "lucide-react";
import type { Project } from "../types";
import { bridge } from "./api";
import { activeTab, closeProject, connect, disconnect, keyOf, type Live, newProject, openProject, openServer, openTape, placeOf, useApp } from "./state";
import { cn, IconButton, Mark, Menu, MenuItem, MenuLine, MenuTitle } from "./ui";

export function Dot({ live }: { live?: Live }) {
  const status = live?.status ?? "off";
  const words = { on: "connected", connecting: "connecting", off: live?.problem ? "failed" : "not connected" }[status];
  return (
    <span role="img" aria-label={words} title={words} className={cn("relative size-1.5 shrink-0 rounded-full",
      status === "on" && "bg-good", status === "connecting" && "calling bg-busy text-busy", status === "off" && (live?.problem ? "bg-ember" : "bg-soft/40"))} />
  );
}

export function Sidebar() {
  const projects = useApp((s) => s.projects);
  const places = useApp((s) => s.hello?.places);
  const kept = useApp((s) => s.kept);
  const tab = useApp((s) => s.tab);
  const others = (places ?? []).filter((p) => !projects.some((x) => x.path === p.path));
  return (
    <nav aria-label="Projects" className="flex h-full flex-col bg-side">
      <div className={cn("drag flex h-11 shrink-0 items-center gap-2 pr-2", bridge.platform === "darwin" ? "pl-20" : "pl-3")}>
        <Mark size={18} /><span className="flex-1 font-semibold">Yamabiko</span>
        <Menu trigger={<button type="button" aria-label="New or open project" className="no-drag grid size-6 place-items-center rounded-md text-soft hover:bg-hover hover:text-ink"><Plus className="size-4" /></button>}>
          <MenuItem onSelect={() => void newProject()}><Plus />New project…</MenuItem>
          <MenuItem onSelect={() => void bridge.pickProject().then(openProject)}><FolderOpen />Open a file with servers…</MenuItem>
          {others.length > 0 && <><MenuLine /><MenuTitle>Found on this computer</MenuTitle></>}
          {others.map((p) => <MenuItem key={p.path} onSelect={() => void openProject(p.path)}>{p.name}</MenuItem>)}
        </Menu>
      </div>
      <div className="min-h-0 flex-1 overflow-y-auto px-2 pb-3">
        {projects.map((p) => <Servers key={p.path} project={p} />)}
      </div>
      {kept.length > 0 && (
        <section aria-label="Tapes" className="flex max-h-[38%] flex-col border-t border-line px-2 py-2">
          <h2 className="px-2 pb-1 text-xs text-soft">Tapes</h2>
          <ul className="overflow-y-auto">
            {kept.map((k) => {
              const now = Date.now() - Date.parse(k.changed) < 4000;
              return (
                <li key={k.path} className={cn("group flex items-center gap-1 rounded-md pr-1 hover:bg-hover", tab === `tape\n${k.path}` && "bg-raised")}>
                  <button type="button" className="flex min-w-0 flex-1 items-center gap-2 px-2 py-1 text-left" onClick={() => void openTape(k.path)}>
                    <FileAudio className="size-3.5 shrink-0 text-soft" /><span className="truncate">{k.name}</span>
                    <time className="ml-auto shrink-0 text-xs text-soft">{now ? "now" : when(k.at)}</time>
                  </button>
                  <IconButton label={`Delete the tape ${k.name}`} className="hidden size-5 group-hover:inline-flex" onClick={() => useApp.setState({ dialog: { type: "deleteTape", path: k.path, name: k.name } })}><Trash2 /></IconButton>
                </li>
              );
            })}
          </ul>
        </section>
      )}
    </nav>
  );
}

const when = (at: string) => {
  const d = new Date(at);
  return d.toDateString() === new Date().toDateString() ? d.toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" }) : d.toLocaleDateString([], { month: "short", day: "numeric" });
};

function Servers({ project }: { project: Project }) {
  const lives = useApp((s) => s.lives);
  const here = useApp((s) => { const p = placeOf(activeTab(s)); return p && keyOf(p); });
  const open = (type: "server" | "remove", name?: string) => useApp.setState({
    dialog: type === "server" ? { type, path: project.path, was: project.servers.find((s) => s.name === name) } : { type, place: { path: project.path, name: name ?? "" } },
  });
  return (
    <section aria-label={project.name} className="group/project mt-2">
      <header className="flex h-6 items-center gap-0.5 pr-1 pl-2 text-xs text-soft">
        <h2 className="min-w-0 flex-1 truncate" title={project.path}>{project.name}</h2>
        <IconButton label="Close project" className="size-5 opacity-0 group-hover/project:opacity-100 focus-visible:opacity-100" onClick={() => void closeProject(project.path)}><X /></IconButton>
        {!project.borrowed && <IconButton label={`Add a server to ${project.name}`} className="size-5" onClick={() => open("server")}><Plus /></IconButton>}
      </header>
      <ul>
        {project.servers.map((s) => {
          const place = { path: project.path, name: s.name };
          const live = lives[keyOf(place)];
          const on = live && live.status !== "off";
          return (
            <li key={s.name} className={cn("group flex items-center rounded-md pr-1 hover:bg-hover", here === keyOf(place) && "bg-raised")}>
              <button type="button" className="flex min-w-0 flex-1 items-center gap-2.5 px-2 py-1 text-left" onClick={() => openServer(place)} onDoubleClick={() => void connect(place)}>
                <Dot live={live} /><span className="truncate">{s.name}</span>
              </button>
              <Menu trigger={<button type="button" aria-label={`More about ${s.name}`} className="grid size-5 place-items-center rounded text-soft opacity-0 group-hover:opacity-100 hover:text-ink focus-visible:opacity-100 data-[state=open]:opacity-100"><MoreHorizontal className="size-3.5" /></button>}>
                <MenuItem onSelect={() => void (on ? disconnect(place) : connect(place))}>{on ? "Disconnect" : "Connect"}</MenuItem>
                {!project.borrowed && <><MenuItem onSelect={() => open("server", s.name)}><Pencil />Edit…</MenuItem><MenuLine /><MenuItem danger onSelect={() => open("remove", s.name)}><Trash2 />Remove…</MenuItem></>}
              </Menu>
            </li>
          );
        })}
      </ul>
      {project.servers.length === 0 && <p className="px-2 py-1 text-xs text-soft">No servers yet.</p>}
    </section>
  );
}
