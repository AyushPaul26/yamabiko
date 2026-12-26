import { Ear, KeyRound, Pencil, Play, Save, Square, Unplug } from "lucide-react";
import type { Json as Value } from "../types";
import { join } from "./command";
import { Json } from "./Json";
import { connect, disconnect, keyOf, listen, type Place, saveTape, serverOf, stopListening, useApp } from "./state";
import { Button, field, Problem } from "./ui";

const versions = ["", "2025-11-25", "2025-06-18", "2025-03-26"];

export function ServerPage({ place }: { place: Place }) {
  const server = useApp((s) => serverOf(s, place));
  const live = useApp((s) => s.lives[keyOf(place)]);
  const heard = useApp((s) => s.listening[keyOf(place)]);
  const borrowed = useApp((s) => s.projects.find((p) => p.path === place.path)?.borrowed);
  if (!server) return null;
  const status = live?.status ?? "off";
  const info = status === "on" ? live?.info : undefined;
  return (
    <div className="h-full overflow-y-auto">
      <div className="mx-auto flex max-w-2xl flex-col gap-5 p-8">
        <header>
          <h1 className="words text-xl font-semibold">{info?.title ?? place.name}</h1>
          <p className="text-soft">{info ? `${info.name} ${info.version}, connected with MCP ${info.protocol}` : status === "connecting" ? "Calling…" : "Not connected"}</p>
        </header>
        {live?.problem && status === "off" && <Problem>{live.problem}</Problem>}
        <div>
          <p className="mb-1 text-xs text-soft">{server.url ? "Address" : "What it runs on your computer"}</p>
          <pre className="rounded-md bg-sheet px-3 py-2 font-mono text-sm break-all whitespace-pre-wrap">{server.url ?? join([server.command ?? "", ...(server.args ?? [])])}</pre>
        </div>
        <div className="flex flex-wrap items-center gap-2">
          {status === "off" && <Button look="main" onClick={() => void connect(place)}><Play />Connect</Button>}
          {status === "connecting" && <Button onClick={() => void disconnect(place)}><Square />Stop</Button>}
          {status === "on" && <><Button onClick={() => void disconnect(place)}><Unplug />Disconnect</Button><Button onClick={() => void saveTape(place)}><Save />Keep the tape</Button></>}
          <Button onClick={() => void listen(place)}><Ear />Listen to another client</Button>
          <Button look="quiet" onClick={() => useApp.setState({ dialog: { type: "variables", place, missing: [] } })}><KeyRound />Variables</Button>
          {!borrowed && <Button look="quiet" onClick={() => useApp.setState({ dialog: { type: "server", path: place.path, was: server } })}><Pencil />Edit</Button>}
          {status === "off" && (
            <label className="ml-auto flex items-center gap-2 text-xs text-soft">Speak
              <select aria-label="Version of MCP" className={`${field} w-auto text-xs`} value={live?.protocol ?? ""} onChange={(e) => {
                const protocol = e.target.value || undefined;
                useApp.setState((s) => ({ lives: { ...s.lives, [keyOf(place)]: { session: "", status: "off", items: {}, trouble: {}, entries: [], ...s.lives[keyOf(place)], protocol } } }));
              }}>
                {versions.map((v) => <option key={v} value={v}>{v ? `MCP ${v}` : "the newest MCP"}</option>)}
              </select>
            </label>
          )}
        </div>
        {heard && (
          <div role="status" aria-label="Listening" className="flex items-center gap-3 rounded-md border border-line px-3 py-2">
            <span className="size-1.5 shrink-0 rounded-full bg-good" />
            <span className="words min-w-0 flex-1">Listening at <span className="font-mono text-xs break-all">{heard.server.url}</span></span>
            <Button size="small" onClick={() => void stopListening(place)}>Stop</Button>
          </div>
        )}
        {info?.instructions && <div><h2 className="mb-1 text-xs text-soft">What it tells the model</h2><p className="words whitespace-pre-line">{info.instructions}</p></div>}
        {info && <div><h2 className="mb-1 text-xs text-soft">What it can do</h2><Json value={info.capabilities as Value} className="rounded-md bg-sheet px-3 py-2" /></div>}
      </div>
    </div>
  );
}
