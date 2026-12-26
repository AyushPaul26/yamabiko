import { Play, Square } from "lucide-react";
import { useMemo } from "react";
import { Group, Panel } from "react-resizable-panels";
import { read, write } from "../json";
import type { Dict, Item } from "../types";
import { Answer } from "./Answer";
import { Code } from "./Code";
import { kinds, titleOf } from "./Explorer";
import { Form } from "./Form";
import { problems } from "./schema";
import { fill, itemOf, keyOf, schemaOf, send, setDraft, stop, type Tab, useApp } from "./state";
import { Badge, Button, Empty, Handle, Kbd, Problem, Tabs } from "./ui";
import { bridge } from "./api";

export function ItemPage({ tab, onFind }: { tab: Extract<Tab, { type: "item" }>; onFind: (n: number) => void }) {
  const item = useApp((s) => itemOf(s, tab));
  const draft = useApp((s) => s.drafts[tab.id]);
  const run = useApp((s) => s.runs[tab.id]);
  const live = useApp((s) => s.lives[keyOf(tab.place)]);
  const schema = useMemo(() => (item ? schemaOf(tab.kind, item) : null), [tab.kind, item]);
  if (!item || !draft || !schema) return <Empty>{live?.status === "on" ? `The server has no ${kinds[tab.kind].one} called ${tab.name} any more.` : `Connect to ${tab.place.name} to use this.`}</Empty>;
  const wrong = draft.text === undefined ? problems(schema, schema, draft.value) : [];
  const on = live?.status === "on";
  const say = { tools: "Call", resources: "Read", templates: "Read", prompts: "Get" }[tab.kind];
  const change = (text: string) => {
    try {
      const value: unknown = read(text);
      if (typeof value === "object" && value !== null && !Array.isArray(value)) return setDraft(tab.id, { value: value as Dict, text: undefined });
    } catch { /* it is not complete yet */ }
    setDraft(tab.id, { text });
  };
  return (
    <Group orientation="horizontal" className="h-full">
      <Panel id="question" defaultSize="50%" minSize="300px">
        <section aria-label="Question" className="flex h-full flex-col">
          <header className="flex h-10 shrink-0 items-center gap-2 border-b border-line px-3">
            {tab.kind !== "resources" && <Tabs label="How to write it" value={draft.text !== undefined ? "json" : draft.mode} onChange={(mode) => draft.text === undefined && setDraft(tab.id, { mode })} options={[["form", "Form"], ["json", "JSON"]]} />}
            {draft.text !== undefined && <span className="text-xs text-ember">not JSON yet</span>}
            <span className="ml-auto flex items-center gap-2">
              {run?.request ? <Button onClick={() => stop(tab.id)}><Square />Stop</Button>
                : <Button look="main" disabled={!on} onClick={() => void send(tab.id)}><Play />{say}<Kbd><span className="text-paper/60">{bridge.platform === "darwin" ? "⌘↵" : "Ctrl ↵"}</span></Kbd></Button>}
            </span>
          </header>
          {draft.mode === "json" || draft.text !== undefined ? (
            <div className="min-h-0 flex-1"><Code label="Arguments" schema={schema} value={draft.text ?? write(draft.value, 2)} onChange={change} /></div>
          ) : (
            <div className="min-h-0 flex-1 overflow-y-auto p-4">
              <About item={item} tab={tab} />
              {tab.kind === "templates" && <p className="words mb-4 font-mono text-xs break-all text-soft">{fill(tab.name, draft.value)}</p>}
              {tab.kind !== "resources" && <Form schema={schema} value={draft.value} onChange={(value) => setDraft(tab.id, { value })} />}
              {/* It helps, and does not forbid. A server has to be tested with wrong values too. */}
              {wrong.length > 0 && <ul aria-label="What does not fit" className="mt-4 border-t border-line pt-3 text-xs text-busy">{wrong.slice(0, 8).map((w) => <li key={w}>{w}</li>)}</ul>}
            </div>
          )}
        </section>
      </Panel>
      <Handle />
      <Panel id="answer" minSize="280px"><Answer run={run} entries={live?.entries ?? []} onFind={onFind} /></Panel>
    </Group>
  );
}

function About({ item, tab }: { item: Item; tab: Extract<Tab, { type: "item" }> }) {
  const a = item.annotations ?? {};
  const signs = tab.kind !== "tools" ? [item.mimeType] : [a.readOnlyHint === true && "only reads", a.idempotentHint === true && "safe to repeat", a.openWorldHint === true && "reaches outside"];
  // A tool that does not say that it is harmless could destroy something. That is what the protocol says.
  const destroys = tab.kind === "tools" && a.destructiveHint === true && a.readOnlyHint !== true;
  return (
    <div className="mb-5">
      <h1 className="words text-[15px] font-semibold">{titleOf(item)}</h1>
      {(item.title || tab.name !== item.name) && <p className="words font-mono text-xs break-all text-soft">{tab.name}</p>}
      {item.description && <p className="words mt-1.5 whitespace-pre-line text-soft">{item.description}</p>}
      <div className="mt-2 flex flex-wrap gap-1.5 empty:hidden">
        {destroys && <Badge tone="ember">can destroy</Badge>}
        {signs.filter(Boolean).map((s) => <Badge key={String(s)}>{s}</Badge>)}
      </div>
      {tab.kind === "tools" && !item.description && <div className="mt-2"><Problem>It has no description. A model will not know when to use it.</Problem></div>}
    </div>
  );
}
