import type { Server } from "../types";

/** Cuts a line as a shell does, with quotes. Nothing in it is run by a shell. */
export function split(line: string): string[] {
  const parts: string[] = [];
  let part: string | null = null;
  let quote = "";
  for (let i = 0; i < line.length; i++) {
    const c = line[i] as string;
    if (quote) {
      if (c === quote) quote = "";
      else if (c === "\\" && quote === '"' && /["\\]/.test(line[i + 1] ?? "")) part = (part ?? "") + (line[++i] ?? "");
      else part = (part ?? "") + c;
    } else if (c === '"' || c === "'") { quote = c; part ??= ""; }
    else if (/\s/.test(c)) { if (part !== null) parts.push(part); part = null; }
    else part = (part ?? "") + c;
  }
  if (part !== null) parts.push(part);
  return parts;
}

export const join = (parts: string[]) =>
  parts.map((p) => (p !== "" && !/[\s"']/.test(p) ? p : `"${p.replace(/["\\]/g, "\\$&")}"`)).join(" ");

/** Reads what the README of a server says to paste, with or without "mcpServers". */
export function pasted(text: string): Server | null {
  let all: unknown;
  for (const attempt of [text, `{${text}}`]) {
    try { all = JSON.parse(attempt); break; } catch { /* the next one */ }
  }
  if (typeof all !== "object" || all === null) return null;
  const servers = (all as { mcpServers?: object; servers?: object }).mcpServers ?? (all as { servers?: object }).servers ?? all;
  const [name, server] = Object.entries(servers)[0] ?? [];
  if (!name || typeof server !== "object" || server === null || !("command" in server || "url" in server)) return null;
  return { ...(server as Server), name };
}
