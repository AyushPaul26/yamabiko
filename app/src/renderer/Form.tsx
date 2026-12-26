import { Plus, X } from "lucide-react";
import { useEffect, useId, useState } from "react";
import { read, write } from "../json";
import type { Dict, Json } from "../types";
import { choices, isDict, resolve, shapeOf, start } from "./schema";
import { Button, cn, field, IconButton, Switch } from "./ui";

interface Part { root: Dict; schema: Json | undefined; value: Json | undefined; onChange: (value: Json | undefined) => void; id?: string; label: string }

/** A form made from a JSON Schema. A field that nobody touched is not sent. */
export function Form({ schema, value, onChange }: { schema: Dict; value: Dict; onChange: (value: Dict) => void }) {
  const names = isDict(resolve(schema, schema).properties) ? Object.keys(resolve(schema, schema).properties as Dict) : [];
  if (names.length === 0) return <p className="text-soft">It needs nothing. Send it.</p>;
  return <Fields root={schema} schema={schema} value={value} onChange={(v) => onChange(isDict(v) ? v : {})} label="" />;
}

function Fields({ root, schema: raw, value, onChange, label }: Part) {
  const schema = resolve(root, raw);
  const now = isDict(value) ? value : {};
  const required = Array.isArray(schema.required) ? schema.required : [];
  return (
    <div className="flex flex-col gap-3.5">
      {Object.entries(schema.properties as Dict).map(([name, part]) => (
        <Field key={name} name={name} full={label ? `${label}.${name}` : name} root={root} schema={part} required={required.includes(name)} value={now[name]}
          onChange={(v) => { const { [name]: _, ...rest } = now; onChange(v === undefined ? rest : { ...now, [name]: v }); }} />
      ))}
    </div>
  );
}

function Field({ name, full, required, root, schema: raw, value, onChange }: { name: string; full: string; required: boolean; root: Dict; schema: Json; value: Json | undefined; onChange: (v: Json | undefined) => void }) {
  const id = useId();
  const schema = resolve(root, raw);
  const shape = shapeOf(schema);
  // Many libraries make a title from the name. It only helps when it says something else.
  const plain = (text: string) => text.toLowerCase().replace(/[\s_-]/g, "");
  const title = typeof schema.title === "string" && plain(schema.title) !== plain(name) ? schema.title : "";
  const type = shape === "list" ? "list" : shape === "choice" ? "" : shape;
  return (
    <div>
      <div className="mb-1 flex items-baseline gap-2">
        <label htmlFor={id} className="font-mono text-sm">{name}</label>
        <span className="text-xs text-soft">{[title, type, required && "required"].filter(Boolean).join(", ")}</span>
      </div>
      {typeof schema.description === "string" && schema.description && <p className="words -mt-0.5 mb-1.5 text-xs whitespace-pre-line text-soft">{schema.description}</p>}
      <Control root={root} schema={schema} value={value} onChange={onChange} id={id} label={full} />
    </div>
  );
}

function Control(p: Part) {
  const { root, value, onChange, id, label } = p;
  const schema = resolve(root, p.schema);
  switch (shapeOf(schema)) {
    case "choice": {
      const all = choices(schema) ?? [];
      const at = all.findIndex((o) => o.value === value);
      return (
        <select id={id} aria-label={label} className={cn(field, "py-[5px]", at < 0 && "text-soft")} value={at} onChange={(e) => onChange(all[Number(e.target.value)]?.value)}>
          <option value={-1}>not sent</option>
          {all.map((o, i) => <option key={i} value={i}>{o.label}</option>)}
        </select>
      );
    }
    case "boolean":
      return (
        <div className="flex h-7 items-center gap-2 text-soft">
          <Switch id={id} label={label} checked={value === true} onChange={onChange} />
          {value === undefined ? "not sent" : value ? "true" : "false"}
          {value !== undefined && <IconButton label="Do not send" className="size-5" onClick={() => onChange(undefined)}><X /></IconButton>}
        </div>
      );
    case "number": case "integer": return <NumberBox {...p} schema={schema} />;
    case "text": {
      const long = typeof value === "string" && (value.length > 60 || value.includes("\n"));
      const all = { id, "aria-label": label, className: field, placeholder: Array.isArray(schema.examples) ? String(schema.examples[0]) : value === undefined ? "not sent" : "empty text", value: typeof value === "string" ? value : "" };
      // An empty box is not sent. To send an empty text, there is the JSON.
      const change = (text: string) => onChange(text === "" ? undefined : text);
      return long ? <textarea {...all} rows={4} onChange={(e) => change(e.target.value)} /> : <input {...all} spellCheck={false} onChange={(e) => change(e.target.value)} />;
    }
    case "object":
      return <div className="border-l border-line pl-3.5"><Fields {...p} schema={schema} /></div>;
    case "list": {
      const items = Array.isArray(value) ? value : [];
      const put = (next: Json[]) => onChange(next);
      return (
        <div className="flex flex-col gap-2">
          {items.map((item, i) => (
            <div key={i} className="flex gap-1.5">
              <div className="min-w-0 flex-1"><Control root={root} schema={schema.items} value={item ?? undefined} label={`${label}[${i}]`} onChange={(v) => put(items.map((x, n) => (n === i ? (v ?? null) : x)))} /></div>
              <IconButton label={`Take ${label}[${i}] out`} onClick={() => put(items.filter((_, n) => n !== i))}><X /></IconButton>
            </div>
          ))}
          <Button size="small" className="self-start" aria-label={`Add to ${label}`} onClick={() => put([...items, start(root, schema.items, true) ?? null])}><Plus />Add</Button>
        </div>
      );
    }
    default: return <JsonBox {...p} />;
  }
}

const numberIn = (text: string): Json | undefined => {
  const n = Number(text);
  if (text.trim() === "" || !Number.isFinite(n)) return undefined;
  return /^\s*-?\d+\s*$/.test(text) && !Number.isSafeInteger(n) ? BigInt(text.trim()) : n;
};

/** Keeps what the person writes, as in "1." or "-", until it is a number. */
function NumberBox({ value, onChange, id, label, schema }: Part & { schema: Dict }) {
  const [text, setText] = useState(value === undefined ? "" : String(value));
  // Another item of a list can come to this box.
  useEffect(() => { if (numberIn(text) !== value) setText(value === undefined ? "" : String(value)); }, [value]); // eslint-disable-line react-hooks/exhaustive-deps
  const wrong = text !== "" && numberIn(text) === undefined;
  const limits = [typeof schema.minimum === "number" && `from ${schema.minimum}`, typeof schema.maximum === "number" && `to ${schema.maximum}`].filter(Boolean).join(" ");
  return (
    <input id={id} aria-label={label} aria-invalid={wrong} inputMode="decimal" className={cn(field, "font-mono", wrong && "border-ember")} placeholder={limits || "not sent"} value={text}
      onChange={(e) => { setText(e.target.value); onChange(numberIn(e.target.value)); }} />
  );
}

const jsonIn = (text: string): Json | undefined => { try { return read(text) as Json; } catch { return undefined; } };

function JsonBox({ value, onChange, id, label }: Part) {
  const [text, setText] = useState(value === undefined ? "" : write(value));
  const wrong = text.trim() !== "" && jsonIn(text) === undefined;
  useEffect(() => { if (write(jsonIn(text)) !== write(value)) setText(value === undefined ? "" : write(value)); }, [value]); // eslint-disable-line react-hooks/exhaustive-deps
  return (
    <textarea id={id} aria-label={label} aria-invalid={wrong} rows={3} spellCheck={false} className={cn(field, "font-mono text-xs", wrong && "border-ember")} placeholder="JSON, or nothing" value={text}
      onChange={(e) => { setText(e.target.value); onChange(jsonIn(e.target.value)); }} />
  );
}
