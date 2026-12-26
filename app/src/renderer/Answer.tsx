import { Copy, Waypoints } from "lucide-react";
import { useEffect, useState } from "react";
import type { Answer as Got, Dict, Entry, Json as Value } from "../types";
import { bridge } from "./api";
import { Code } from "./Code";
import { Json } from "./Json";
import { isDict } from "./schema";
import type { Run } from "./state";
import { Badge, Empty, IconButton, Problem, Tabs } from "./ui";
import { time } from "./Wire";

/** What came back, for a person to read or as it was. */
export function Answer({ run, entries, onFind }: { run?: Run; entries: Entry[]; onFind: (n: number) => void }) {
  const [as, setAs] = useState<"read" | "json">("read");
  if (run?.request) return <Waiting run={run} entries={entries} />;
  if (run?.problem) return <div className="p-4"><Problem>{run.problem}</Problem></div>;
  const got = run?.answer;
  if (!got) return <Empty>The answer comes here.</Empty>;
  const failed = got.result?.isError === true;
  return (
    <section aria-label="Answer" className="flex h-full min-h-0 flex-col">
      <header className="flex h-10 shrink-0 items-center gap-2 border-b border-line px-3">
        <Badge tone={got.error || failed ? "ember" : "good"}>{got.error ? `Error ${got.error.code}` : failed ? "The tool failed" : "Answered"}</Badge>
        <span className="text-xs text-soft">{time(got.ms)}</span>
        <span className="ml-auto flex items-center gap-1">
          <Tabs label="How to see the answer" value={as} onChange={setAs} options={[["read", "Read"], ["json", "JSON"]]} />
          <IconButton label="Copy the JSON" onClick={() => void bridge.copy(JSON.stringify(got.error ?? got.result, null, 2))}><Copy /></IconButton>
          <IconButton label="Show it in the console" onClick={() => onFind(got.n)}><Waypoints /></IconButton>
        </span>
      </header>
      <div className="min-h-0 flex-1 overflow-y-auto">
        {as === "json" ? <Code label="Answer" value={JSON.stringify(got.error ?? got.result, null, 2)} /> : <Read got={got} failed={failed} />}
      </div>
    </section>
  );
}

function Waiting({ run, entries }: { run: Run; entries: Entry[] }) {
  const [now, setNow] = useState(Date.now());
  useEffect(() => { const t = setInterval(() => setNow(Date.now()), 100); return () => clearInterval(t); }, []);
  const since = run.since ?? now;
  const last = entries.findLast((e) => e.msg?.method === "notifications/progress" && Date.parse(e.at) >= since)?.msg?.params;
  const part = last && typeof last.progress === "number" && typeof last.total === "number" && last.total > 0 ? last.progress / last.total : null;
  return (
    <Empty>
      <div className="flex w-52 flex-col items-center gap-3">
        <span className="calling relative size-2 rounded-full bg-busy text-busy" />
        <span role="status">{last?.message ? String(last.message) : "Waiting"}, {((now - since) / 1000).toFixed(1)} s</span>
        {part !== null && <div role="progressbar" aria-valuenow={Math.round(part * 100)} className="h-1 w-full overflow-hidden rounded bg-raised"><div className="h-full bg-ink transition-[width]" style={{ width: `${part * 100}%` }} /></div>}
      </div>
    </Empty>
  );
}

function Read({ got, failed }: { got: Got; failed: boolean }) {
  if (got.error) return <div className="flex flex-col gap-3 p-4"><Problem>{got.error.message}</Problem>{got.error.data !== undefined && <Json value={got.error.data} />}</div>;
  const r = got.result ?? {};
  const list = (v: Value | undefined) => (Array.isArray(v) ? v.filter(isDict) : []);
  const messages = list(r.messages);
  const blocks = [...list(r.content), ...list(r.contents)];
  // Many servers send the same thing twice, as text and as data. Once is enough to read.
  const same = r.structuredContent !== undefined && blocks.length === 1 && sameJson(blocks[0]?.text, r.structuredContent);
  return (
    <div className="flex flex-col gap-3 p-4">
      {got.doubt && <Problem>{`A client may not accept this answer: ${got.doubt}`}</Problem>}
      {messages.map((m, i) => <div key={i}><p className="mb-1 text-xs text-soft">{String(m.role)}</p>{isDict(m.content) && <Block block={m.content} />}</div>)}
      {!same && blocks.map((b, i) => (failed ? <Problem key={i}>{String(b.text ?? JSON.stringify(b))}</Problem> : <Block key={i} block={b} />))}
      {r.structuredContent !== undefined && <Json value={r.structuredContent} />}
      {messages.length + blocks.length === 0 && r.structuredContent === undefined && <p className="text-soft">It answered with nothing.</p>}
    </div>
  );
}

const parse = (text: Value | undefined): Value | undefined => {
  if (typeof text !== "string" || !/^\s*[[{]/.test(text)) return undefined;
  try { return JSON.parse(text) as Value; } catch { return undefined; }
};
const order = (v: Value): Value => (Array.isArray(v) ? v.map(order) : isDict(v) ? Object.fromEntries(Object.entries(v).sort(([a], [b]) => (a < b ? -1 : 1)).map(([k, x]) => [k, order(x)])) : v);
const sameJson = (text: Value | undefined, data: Value) => { const p = parse(text); return p !== undefined && JSON.stringify(order(p)) === JSON.stringify(order(data)); };

function Block({ block }: { block: Dict }) {
  const inside = isDict(block.resource) ? block.resource : block;
  const kind = String(inside.mimeType ?? "");
  const bytes = inside.data ?? inside.blob;
  // Only what was said is shown. A page of a server never runs here.
  if (typeof bytes === "string") {
    if (kind.startsWith("image/")) return <img alt={String(inside.uri ?? "An image from the server")} src={`data:${kind};base64,${bytes}`} className="max-h-96 max-w-full self-start rounded-md border border-line" />;
    if (kind.startsWith("audio/")) return <audio controls src={`data:${kind};base64,${bytes}`} />;
    return <p className="text-soft">{kind || "Bytes"}, {Math.round((bytes.length * 3) / 4).toLocaleString()} bytes</p>;
  }
  if (typeof inside.text === "string") {
    const data = parse(inside.text);
    return data !== undefined ? <Json value={data} /> : <pre className="font-sans text-[13px] leading-relaxed break-words whitespace-pre-wrap">{inside.text}</pre>;
  }
  return <Json value={block} />;
}
