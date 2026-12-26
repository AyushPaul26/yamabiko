import { useMemo } from "react";
import { write } from "../json";
import type { Json as Value } from "../types";

const parts = /("(?:\\.|[^"\\])*")(\s*:)?|\b(?:true|false|null)\b|-?\d+(?:\.\d+)?(?:[eE][+-]?\d+)?/g;

/** JSON with colours, for the places where an editor would be too much. */
export function Json({ value, className = "" }: { value: Value | undefined; className?: string }) {
  const lines = useMemo(() => {
    const text = write(value, 2) ?? "";
    const out: (string | { kind: string; text: string })[] = [];
    let at = 0;
    for (const m of text.matchAll(parts)) {
      out.push(text.slice(at, m.index));
      const kind = m[2] ? "json-key" : m[1] ? "json-text" : "json-other";
      out.push({ kind, text: m[1] ?? m[0] }, m[2] ?? "");
      at = m.index + m[0].length;
    }
    out.push(text.slice(at));
    return out;
  }, [value]);
  return <pre className={`font-mono text-xs leading-[1.6] break-words whitespace-pre-wrap ${className}`}>{lines.map((l, i) => (typeof l === "string" ? l : <span key={i} className={l.kind}>{l.text}</span>))}</pre>;
}
