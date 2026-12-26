import { Braces, FileText, MessageSquareText, RefreshCw, Search, SquareFunction } from "lucide-react";
import { useState } from "react";
import type { Item, Kind } from "../types";
import { activeTab, connect, disconnect, idOf, KINDS, keyOf, openItem, openServer, type Place, placeOf, refreshAll, useApp } from "./state";
import { Dot } from "./Sidebar";
import { Button, cn, Empty, field, IconButton } from "./ui";

export const kinds: Record<Kind, { title: string; one: string; icon: typeof Braces }> = {
  tools: { title: "Tools", one: "tool", icon: SquareFunction }, resources: { title: "Resources", one: "resource", icon: FileText },
  templates: { title: "Templates", one: "template", icon: Braces }, prompts: { title: "Prompts", one: "prompt", icon: MessageSquareText },
};
export const titleOf = (item: Item) => item.title ?? item.name;

export function Explorer() {
  const place = useApp((s) => placeOf(activeTab(s)));
  if (!place) return <Empty>Choose a server.</Empty>;
  return <Of key={keyOf(place)} place={place} />;
}

function Of({ place }: { place: Place }) {
  const live = useApp((s) => s.lives[keyOf(place)]);
  const [words, setWords] = useState("");
  const on = live?.status === "on";
  const has = (i: Item) => `${i.name} ${i.title ?? ""} ${i.uri ?? ""} ${i.description ?? ""}`.toLowerCase().includes(words.toLowerCase());
  return (
    <section aria-label="Explorer" className="flex h-full flex-col bg-sheet">
      <header className="drag flex h-11 shrink-0 items-center gap-2 px-3">
        <button type="button" className="no-drag flex min-w-0 flex-1 items-center gap-2 text-left" onClick={() => openServer(place)}><Dot live={live} /><strong className="truncate font-semibold">{place.name}</strong></button>
        <span className="no-drag flex items-center gap-1">
          {on && <IconButton label="Ask for everything again" onClick={() => void refreshAll(place)}><RefreshCw /></IconButton>}
          {live && live.status !== "off" ? <Button size="small" look="quiet" onClick={() => void disconnect(place)}>{on ? "Disconnect" : "Stop"}</Button> : <Button size="small" look="main" onClick={() => void connect(place)}>Connect</Button>}
        </span>
      </header>
      {live && Object.keys(live.items).length > 0 ? (
        <>
          <div className="relative px-2 pb-2"><Search className="absolute top-2 left-4.5 size-3.5 text-soft" /><input aria-label="Filter" placeholder="Filter" className={cn(field, "pl-7")} value={words} onChange={(e) => setWords(e.target.value)} /></div>
          <div className="min-h-0 flex-1 overflow-y-auto px-2 pb-3">
            {KINDS.map((kind) => <List key={kind} kind={kind} place={place} items={live.items[kind]?.filter(has)} trouble={live.trouble[kind]} />)}
          </div>
        </>
      ) : (
        <Empty>{live?.status === "connecting" ? "Calling…" : on ? "It has nothing to show." : "Connect to see what it has."}</Empty>
      )}
    </section>
  );
}

function List({ kind, place, items, trouble }: { kind: Kind; place: Place; items?: Item[]; trouble?: string }) {
  const tab = useApp((s) => s.tab);
  if (!items?.length && !trouble) return null;
  const { title, icon: Icon } = kinds[kind];
  return (
    <section aria-label={title} className="mb-3">
      <h3 className="flex justify-between px-2 pb-0.5 text-xs text-soft">{title}<span>{items?.length}</span></h3>
      {trouble && <p className="px-2 text-xs text-ember">{trouble}</p>}
      <ul>
        {items?.map((item) => {
          const id = idOf(kind, item);
          return (
            <li key={id}>
              <button type="button" title={item.description} aria-current={tab === `${kind}\n${keyOf(place)}\n${id}`} onClick={() => openItem(place, kind, item)}
                className="flex w-full items-center gap-2 rounded-md px-2 py-1 text-left hover:bg-hover aria-[current=true]:bg-raised">
                <Icon className="size-3.5 shrink-0 text-soft" /><span className="truncate">{kind === "tools" || kind === "prompts" ? item.name : titleOf(item)}</span>
              </button>
            </li>
          );
        })}
      </ul>
    </section>
  );
}
