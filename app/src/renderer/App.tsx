import { FileAudio, FolderOpen, Plus, Save, X } from "lucide-react";
import { Tooltip } from "radix-ui";
import { useState } from "react";
import { Group, Panel, useDefaultLayout } from "react-resizable-panels";
import { bridge } from "./api";
import { Dialogs } from "./dialogs";
import { Explorer, kinds } from "./Explorer";
import { ItemPage } from "./ItemPage";
import { Palette } from "./Palette";
import { ServerPage } from "./ServerPage";
import { Dot, Sidebar } from "./Sidebar";
import { activeTab, closeTab, dismiss, itemOf, keyOf, newProject, openProject, placeOf, saveTape, type Tab, useApp } from "./state";
import { TapePage } from "./TapePage";
import { Button, cn, Empty, Handle, IconButton, Kbd, Mark } from "./ui";
import { Wire } from "./Wire";

export function App() {
  const ready = useApp((s) => s.hello !== null);
  const none = useApp((s) => s.projects.length === 0 && s.tabs.length === 0);
  const layout = useDefaultLayout({ id: "window", storage: localStorage });
  const active = useApp(activeTab);
  if (!ready) return <div className="drag h-full" />;
  return (
    <Tooltip.Provider delayDuration={500}>
      <Group orientation="horizontal" className="h-full" defaultLayout={layout.defaultLayout} onLayoutChanged={layout.onLayoutChanged}>
        <Panel id="side" defaultSize="220px" minSize="180px" maxSize="360px"><Sidebar /></Panel>
        <Handle />
        {none ? <Panel id="main"><Welcome /></Panel> : (
          <>
            {active?.type !== "tape" && active && <><Panel id="explorer" defaultSize="250px" minSize="200px" maxSize="420px"><Explorer /></Panel><Handle /></>}
            <Panel id="main" minSize="420px"><Desk active={active} /></Panel>
          </>
        )}
      </Group>
      <Dialogs />
      <Palette />
      <Notes />
    </Tooltip.Provider>
  );
}

function Desk({ active }: { active: Tab | null }) {
  const consoleOn = useApp((s) => s.console);
  const place = placeOf(active);
  const live = useApp((s) => (place ? s.lives[keyOf(place)] : undefined));
  const [find, setFind] = useState<number>();
  const layout = useDefaultLayout({ id: "desk", storage: localStorage });
  const show = (n: number) => { useApp.setState({ console: true }); setFind(undefined); requestAnimationFrame(() => setFind(n)); };
  return (
    <div className="flex h-full flex-col">
      <TabBar />
      {!active ? <Empty><div>Choose a server on the left, or press <Kbd>{bridge.platform === "darwin" ? "⌘K" : "Ctrl K"}</Kbd></div></Empty> : (
        <Group orientation="vertical" className="min-h-0 flex-1" defaultLayout={layout.defaultLayout} onLayoutChanged={layout.onLayoutChanged}>
          <Panel id="page" minSize="180px">
            {active.type === "server" && <ServerPage key={active.id} place={active.place} />}
            {active.type === "item" && <ItemPage key={active.id} tab={active} onFind={show} />}
            {active.type === "tape" && <TapePage key={active.id} path={active.path} />}
          </Panel>
          {consoleOn && place && (
            <>
              <Handle down />
              <Panel id="console" defaultSize="32%" minSize="90px">
                <section aria-label="Console" className="h-full bg-paper">
                  <Wire key={live?.session} entries={live?.entries ?? []} find={find} tools={<>
                    <IconButton label="Save the tape" disabled={live?.status !== "on"} onClick={() => void saveTape(place, true)}><Save /></IconButton>
                    <IconButton label="Hide the console" onClick={() => useApp.setState({ console: false })}><X /></IconButton>
                  </>} />
                </section>
              </Panel>
            </>
          )}
        </Group>
      )}
    </div>
  );
}

function TabBar() {
  const { tabs, tab } = useApp();
  return (
    <div className="drag flex h-11 shrink-0 items-end border-b border-line bg-side">
      <div role="tablist" aria-label="Open" className="flex min-w-0 overflow-x-auto [scrollbar-width:none]">{tabs.map((t) => <TabHead key={t.id} tab={t} active={t.id === tab} />)}</div>
    </div>
  );
}

function TabHead({ tab, active }: { tab: Tab; active: boolean }) {
  const live = useApp((s) => (tab.type === "tape" ? undefined : s.lives[keyOf(tab.place)]));
  const item = useApp((s) => itemOf(s, tab));
  const busy = useApp((s) => Boolean(s.runs[tab.id]?.request));
  const name = tab.type === "server" ? tab.place.name : tab.type === "tape" ? tab.title : tab.kind === "tools" || tab.kind === "prompts" ? tab.name : (item?.title ?? item?.name ?? tab.name);
  const Icon = tab.type === "item" ? kinds[tab.kind].icon : FileAudio;
  return (
    <div className={cn("no-drag group relative flex h-9 max-w-52 shrink-0 items-center border-r border-line", active ? "bg-paper" : "text-soft hover:text-ink")} onAuxClick={(e) => e.button === 1 && closeTab(tab.id)}>
      <button type="button" role="tab" aria-selected={active} className="flex h-full min-w-0 items-center gap-2 pr-1 pl-3" onClick={() => useApp.setState({ tab: tab.id })}>
        {tab.type === "server" ? <Dot live={live} /> : <Icon className={cn("size-3.5 shrink-0 text-soft", busy && "animate-pulse text-busy")} />}<span className="truncate">{name}</span>
      </button>
      <button type="button" aria-label={`Close ${name}`} className={cn("mr-1.5 grid size-4 place-items-center rounded text-soft opacity-0 group-hover:opacity-100 hover:bg-raised hover:text-ink focus-visible:opacity-100", active && "opacity-100")} onClick={() => closeTab(tab.id)}><X className="size-3" /></button>
    </div>
  );
}

function Welcome() {
  const places = useApp((s) => s.hello?.places ?? []);
  return (
    <div className="flex h-full flex-col">
      <div className="drag h-11 shrink-0" />
      <div className="grid flex-1 place-items-center pb-20">
        <div className="flex w-[380px] flex-col items-center text-center">
          <Mark size={92} />
          <h1 className="mt-6 text-xl font-semibold">Connect. Call. See every word.</h1>
          <p className="mt-1.5 text-soft">A project is a file with MCP servers, the same one that Claude Code and Cursor use.</p>
          <div className="mt-6 flex gap-2"><Button look="main" onClick={() => void newProject()}><Plus />New project</Button><Button onClick={() => void bridge.pickProject().then(openProject)}><FolderOpen />Open a file</Button></div>
          {places.length > 0 && (
            <div className="mt-9 w-full text-left">
              <h2 className="mb-1.5 text-xs text-soft">Found on this computer. Opening one runs nothing.</h2>
              <ul className="overflow-hidden rounded-lg border border-line">{places.map((p) => <li key={p.path} className="border-b border-line last:border-0"><button type="button" className="flex w-full items-baseline gap-3 px-3 py-2 text-left hover:bg-hover" onClick={() => void openProject(p.path)}>{p.name}<span className="ml-auto truncate font-mono text-xs text-soft">{p.path.replace(/^\/(Users|home)\/[^/]+/, "~")}</span></button></li>)}</ul>
            </div>
          )}
        </div>
      </div>
    </div>
  );
}

function Notes() {
  const notes = useApp((s) => s.notes);
  return (
    <div aria-live="polite" className="fixed right-4 bottom-4 z-50 flex w-80 flex-col gap-2">
      {notes.map((n) => <button type="button" key={n.id} onClick={() => dismiss(n.id)} className={cn("rounded-lg border border-line bg-sheet px-3.5 py-2.5 text-left break-words shadow-xl", n.bad && "text-ember")}>{n.text}</button>)}
    </div>
  );
}
