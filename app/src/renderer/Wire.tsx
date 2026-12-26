import { ArrowLeft, ArrowRight, Info, Terminal } from "lucide-react";
import { memo, useEffect, useMemo, useRef, useState } from "react";
import { write } from "../json";
import type { Entry, Json as Value } from "../types";
import { isDict } from "./schema";
import { Json } from "./Json";
import { cn, Empty, field } from "./ui";

/** The most that is drawn at once. The rest is in the tape. */
const MOST = 600;

interface Line { entry: Entry; title: string; about: string; bad: boolean }

/** Says in a few words what an entry is. An answer has the name of its question. */
export function describe(entry: Entry, question?: Entry): Line {
  const { msg, from, text, http } = entry;
  if (!msg) {
    const status = http?.status ? `${http.status} ` : "";
    const what = text || (http?.method ? `${http.method} ${http.url}` : "");
    // The server can only speak in messages. Anything else there breaks other clients.
    const lost = from === "server" && !http;
    return { entry, title: from === "stderr" ? "log" : from === "note" ? "note" : lost ? "not a message" : "HTTP", about: status + what, bad: lost || (http?.status ?? 0) >= 400 };
  }
  const name = (p: Value | undefined) => (isDict(p) ? String(p.name ?? p.uri ?? "") : "");
  if (msg.method) {
    const progress = msg.method === "notifications/progress" && msg.params ? `${msg.params.progress ?? ""}${msg.params.total ? ` of ${msg.params.total}` : ""} ${msg.params.message ?? ""}` : "";
    return { entry, title: msg.method, about: name(msg.params) || progress, bad: false };
  }
  const failed = isDict(msg.result) && msg.result.isError === true;
  const asks = isDict(msg.result) && msg.result.resultType === "input_required";
  return {
    entry, title: question?.msg?.method ?? "answer", bad: Boolean(msg.error) || failed,
    about: [name(question?.msg?.params), msg.error ? `${msg.error.message} (${msg.error.code})` : failed ? "the tool failed" : asks ? "asks for something first" : ""].filter(Boolean).join(": "),
  };
}

/** Everything that was said, in order. */
export function Wire({ entries, find, tools }: { entries: Entry[]; find?: number; tools?: React.ReactNode }) {
  const [words, setWords] = useState("");
  const [open, setOpen] = useState<number | null>(null);
  const place = useRef<HTMLDivElement>(null);
  const atEnd = useRef(true);
  const lines = useMemo(() => {
    const by = new Map(entries.map((e) => [e.n, e]));
    const all = entries.map((e) => describe(e, e.answers ? by.get(e.answers) : undefined));
    const w = words.toLowerCase();
    return w ? all.filter((l) => `${l.title} ${l.about} ${l.entry.text ?? ""} ${write(l.entry.msg ?? "")}`.toLowerCase().includes(w)) : all;
  }, [entries, words]);
  const shown = lines.slice(-MOST);

  useEffect(() => { if (atEnd.current && place.current) place.current.scrollTop = place.current.scrollHeight; }, [lines]);
  useEffect(() => {
    if (!find) return;
    setWords(""); setOpen(find); atEnd.current = false;
    requestAnimationFrame(() => place.current?.querySelector(`[data-n="${find}"]`)?.scrollIntoView({ block: "center" }));
  }, [find]);

  return (
    <div className="flex h-full min-h-0 flex-col">
      <div className="flex h-9 shrink-0 items-center gap-2 border-b border-line px-3">
        <input aria-label="Find in what was said" placeholder="Find in what was said" className={cn(field, "h-6 max-w-64 border-0 bg-raised text-xs")} value={words} onChange={(e) => setWords(e.target.value)} />
        <span className="text-xs text-soft">{lines.length > MOST ? `the last ${MOST} of ${lines.length}` : lines.length}</span>
        <span className="ml-auto flex items-center gap-1">{tools}</span>
      </div>
      <div ref={place} className="min-h-0 flex-1 overflow-y-auto" onScroll={(e) => { const t = e.currentTarget; atEnd.current = t.scrollHeight - t.scrollTop - t.clientHeight < 30; }}>
        {shown.length === 0 && <Empty>{words ? "Nobody said that." : "Nothing was said yet."}</Empty>}
        {shown.map((l) => <Row key={l.entry.n} line={l} open={open === l.entry.n} onOpen={setOpen} />)}
      </div>
    </div>
  );
}

const icons = { client: ArrowRight, server: ArrowLeft, stderr: Terminal, note: Info };
const voices = { client: "from the client", server: "from the server", stderr: "log of the server", note: "from Yamabiko" };

const Row = memo(function Row({ line, open, onOpen }: { line: Line; open: boolean; onOpen: (n: number | null) => void }) {
  const { entry: e, title, about, bad } = line;
  const Icon = icons[e.from];
  const quiet = e.from === "stderr" || e.from === "note";
  return (
    <div data-n={e.n} className={cn("border-b border-line/50", open && "bg-sheet")}>
      <button type="button" aria-expanded={open} onClick={() => onOpen(open ? null : e.n)} className="flex w-full items-center gap-2.5 px-3 py-[3px] text-left font-mono text-xs hover:bg-hover">
        <time className="shrink-0 text-soft/70">{new Date(e.at).toLocaleTimeString([], { hour12: false })}</time>
        <Icon aria-label={voices[e.from]} className={cn("size-3 shrink-0", e.from === "server" ? "text-good" : "text-soft", bad && "text-ember")} />
        <span className={cn("shrink-0", quiet && "text-soft", bad && "text-ember")}>{title}</span>
        <span className={cn("min-w-0 flex-1 truncate text-soft", bad && "text-ember")}>{about}</span>
        {e.ms !== undefined && <span className="shrink-0 text-soft">{time(e.ms)}</span>}
      </button>
      {open && (
        <div className="px-3 pt-1 pb-3 pl-9">
          {e.http && <p className="words mb-1.5 font-mono text-xs break-all text-soft">{[e.http.method, e.http.url, e.http.status].filter(Boolean).join(" ")}{Object.entries(e.http.headers ?? {}).map(([k, v]) => <span key={k} className="block">{k}: {v}</span>)}</p>}
          {e.msg ? <Json value={e.msg as Value} /> : <pre className="font-mono text-xs whitespace-pre-wrap">{e.text}</pre>}
        </div>
      )}
    </div>
  );
});

export const time = (ms: number) => (ms < 1 ? "<1 ms" : ms < 1000 ? `${Math.round(ms)} ms` : `${(ms / 1000).toFixed(1)} s`);
