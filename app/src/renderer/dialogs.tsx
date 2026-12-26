import { Plus, X } from "lucide-react";
import { useEffect, useState } from "react";
import type { Dict, Listened, Question, Server } from "../types";
import { bridge, say } from "./api";
import { join, pasted, split } from "./command";
import { Form } from "./Form";
import { problems, start } from "./schema";
import { connect, deleteTape, keyOf, note, type Place, removeServer, reply, saveServer, stopListening, useApp } from "./state";
import { Button, cn, field, IconButton, Modal, Problem, Tabs } from "./ui";

export function Dialogs() {
  const dialog = useApp((s) => s.dialog);
  const asked = useApp((s) => s.asks[0]);
  const close = () => useApp.setState({ dialog: null });
  if (asked) return <Asked key={asked.ask} id={asked.ask} session={asked.session} question={asked.question} />;
  switch (dialog?.type) {
    case "server": return <ServerForm key={dialog.was?.name} path={dialog.path} was={dialog.was} onClose={close} />;
    case "variables": return <Variables place={dialog.place} missing={dialog.missing} then={dialog.then} onClose={close} />;
    case "listen": return <Listen place={dialog.place} heard={dialog.heard} onClose={close} />;
    case "remove": return (
      <Modal title={`Remove ${dialog.place.name}?`} about="It goes out of the file. The server itself stays where it is." onClose={close}>
        <footer className="flex justify-end gap-2 p-5"><Button onClick={close}>Keep it</Button><Button look="danger" onClick={() => void removeServer(dialog.place)}>Remove</Button></footer>
      </Modal>
    );
    case "deleteTape": return (
      <Modal title={`Delete the tape ${dialog.name}?`} about="The file goes away, and what it has cannot come back." onClose={close}>
        <footer className="flex justify-end gap-2 p-5"><Button onClick={close}>Keep it</Button><Button look="danger" onClick={() => void deleteTape(dialog.path)}>Delete</Button></footer>
      </Modal>
    );
    default: return null;
  }
}

type Pair = [string, string];
const pairs = (o?: Record<string, string>): Pair[] => Object.entries(o ?? {});
const object = (p: Pair[]) => (p.some(([k]) => k.trim()) ? Object.fromEntries(p.filter(([k]) => k.trim()).map(([k, v]) => [k.trim(), v])) : undefined);

function Pairs({ title, value, onChange, names }: { title: string; value: Pair[]; onChange: (p: Pair[]) => void; names: [string, string] }) {
  return (
    <fieldset>
      <legend className="mb-1 text-xs text-soft">{title}</legend>
      {value.map(([k, v], i) => (
        <div key={i} className="mb-1.5 flex gap-1.5">
          <input aria-label={`${title}, name ${i + 1}`} placeholder={names[0]} spellCheck={false} className={cn(field, "w-2/5 font-mono text-xs")} value={k} onChange={(e) => onChange(value.map((p, n) => (n === i ? [e.target.value, p[1]] : p)))} />
          <input aria-label={`${title}, value ${i + 1}`} placeholder={names[1]} spellCheck={false} className={cn(field, "font-mono text-xs")} value={v} onChange={(e) => onChange(value.map((p, n) => (n === i ? [p[0], e.target.value] : p)))} />
          <IconButton label="Take it out" onClick={() => onChange(value.filter((_, n) => n !== i))}><X /></IconButton>
        </div>
      ))}
      <Button size="small" aria-label={`Add to ${title}`} onClick={() => onChange([...value, ["", ""]])}><Plus />Add</Button>
    </fieldset>
  );
}

function ServerForm({ path, was, onClose }: { path: string; was?: Server; onClose: () => void }) {
  const [kind, setKind] = useState<"command" | "address">(was?.url ? "address" : "command");
  const [name, setName] = useState(was?.name ?? "");
  const [line, setLine] = useState(was?.command ? join([was.command, ...(was.args ?? [])]) : "");
  const [url, setUrl] = useState(was?.url ?? "");
  const [cwd, setCwd] = useState(was?.cwd ?? "");
  const [env, setEnv] = useState(pairs(was?.env));
  const [headers, setHeaders] = useState(pairs(was?.headers));
  const [problem, setProblem] = useState("");
  const take = (s: Server) => {
    setKind(s.url ? "address" : "command"); setName(s.name); setUrl(s.url ?? ""); setCwd(s.cwd ?? "");
    setLine(s.command ? join([s.command, ...(s.args ?? [])]) : ""); setEnv(pairs(s.env)); setHeaders(pairs(s.headers));
  };
  const paste = (e: React.ClipboardEvent) => { const s = pasted(e.clipboardData.getData("text")); if (s) { e.preventDefault(); take(s); } };
  const save = async () => {
    const [command, ...args] = split(line);
    const server: Server = kind === "address" ? { name, url: url.trim(), headers: object(headers) } : { name, command, args: args.length ? args : undefined, env: object(env), cwd: cwd.trim() || undefined };
    try { await saveServer(path, was, server); } catch (error) { setProblem(say(error)); }
  };
  return (
    <Modal wide title={was ? `Edit ${was.name}` : "Add a server"} about="You can paste the JSON that its README has." onClose={onClose}>
      <form className="flex min-h-0 flex-col" onPaste={paste} onSubmit={(e) => { e.preventDefault(); void save(); }}>
        <div className="flex min-h-0 flex-col gap-4 overflow-y-auto px-5 py-3">
          <Tabs label="How to reach it" value={kind} onChange={setKind} options={[["command", "Command"], ["address", "Address"]]} />
          <label className="block"><span className="mb-1 block text-xs text-soft">Name</span><input autoFocus className={field} spellCheck={false} value={name} onChange={(e) => setName(e.target.value)} /></label>
          {kind === "command" ? (
            <>
              <label className="block"><span className="mb-1 block text-xs text-soft">Command</span><input className={cn(field, "font-mono text-xs")} spellCheck={false} placeholder="npx -y my-server" value={line} onChange={(e) => setLine(e.target.value)} /></label>
              <Pairs title="Environment" value={env} onChange={setEnv} names={["API_KEY", "${API_KEY}"]} />
              <label className="block"><span className="mb-1 block text-xs text-soft">Folder, from where the project is</span><input className={cn(field, "font-mono text-xs")} spellCheck={false} placeholder="the same" value={cwd} onChange={(e) => setCwd(e.target.value)} /></label>
            </>
          ) : (
            <>
              <label className="block"><span className="mb-1 block text-xs text-soft">Address</span><input className={cn(field, "font-mono text-xs")} spellCheck={false} placeholder="https://example.com/mcp" value={url} onChange={(e) => setUrl(e.target.value)} /></label>
              <Pairs title="Headers" value={headers} onChange={setHeaders} names={["Authorization", "Bearer ${TOKEN}"]} />
            </>
          )}
          <p className="text-xs text-soft">Write a secret as <code className="font-mono">{"${NAME}"}</code>. The file only gets the name, and Yamabiko asks you for the value.</p>
          {problem && <Problem>{problem}</Problem>}
        </div>
        <footer className="flex justify-end gap-2 px-5 pt-2 pb-5"><Button onClick={onClose}>Cancel</Button><Button look="main" type="submit">Save</Button></footer>
      </form>
    </Modal>
  );
}

function Variables({ place, missing, then, onClose }: { place: Place; missing: string[]; then?: () => unknown; onClose: () => void }) {
  const [known, setKnown] = useState<string[]>([]);
  const [values, setValues] = useState<Record<string, string>>({});
  const [more, setMore] = useState("");
  const load = () => void bridge.variables(place.path).then(setKnown);
  useEffect(load, [place.path]);
  const names = [...new Set([...missing, ...known, ...Object.keys(values)])];
  const save = async () => {
    try {
      for (const [name, value] of Object.entries(values)) if (value) await bridge.setVariable(place.path, name, value);
      onClose();
      if (then) await then();
      else if (missing.length > 0) await connect(place);
      else note("Connect again to use them");
    } catch (error) { note(say(error), true); }
  };
  return (
    <Modal title={missing.length > 0 ? `${place.name} needs ${missing.length === 1 ? "a value" : "some values"}` : "Variables"} about="They are kept on this computer, encrypted, and never go to the file." onClose={onClose}>
      <form onSubmit={(e) => { e.preventDefault(); void save(); }}>
        <div className="flex max-h-[45vh] flex-col gap-3 overflow-y-auto px-5 py-3">
          {names.map((name) => (
            <div key={name} className="flex items-end gap-1.5">
              <label className="block flex-1"><span className="mb-1 block font-mono text-xs">{name}</span>
                <input type="password" autoComplete="off" autoFocus={name === missing[0]} className={field} placeholder={known.includes(name) ? "it has a value" : ""} value={values[name] ?? ""} onChange={(e) => setValues({ ...values, [name]: e.target.value })} /></label>
              {known.includes(name) && <IconButton label={`Forget ${name}`} className="mb-0.5" onClick={() => void bridge.setVariable(place.path, name, null).then(load)}><X /></IconButton>}
            </div>
          ))}
          {missing.length === 0 && (
            <div className="flex gap-1.5">
              <input aria-label="Name of a new variable" placeholder="NAME" spellCheck={false} className={cn(field, "font-mono text-xs")} value={more} onChange={(e) => setMore(e.target.value.replace(/\W/g, ""))} />
              <Button disabled={!/^[A-Za-z_]/.test(more)} onClick={() => { setValues({ [more]: "", ...values }); setMore(""); }}>Add</Button>
            </div>
          )}
        </div>
        <footer className="flex justify-end gap-2 px-5 pt-2 pb-5"><Button onClick={onClose}>Cancel</Button><Button look="main" type="submit">{missing.length > 0 && !then ? "Keep and connect" : "Keep"}</Button></footer>
      </form>
    </Modal>
  );
}

/** What to write in the configuration of another client, so that what it says is in a tape. */
function Listen({ place, heard, onClose }: { place: Place; heard: Listened; onClose: () => void }) {
  const text = JSON.stringify({ mcpServers: { [place.name]: heard.server } }, null, 2);
  const url = heard.server.url;
  return (
    <Modal wide title={`Listen to another client of ${place.name}`} about="Put this in the configuration of the client, in the place of the server. Then use the client." onClose={onClose}>
      <div className="px-5 py-3">
        <pre aria-label="Configuration" className="words max-h-[40vh] overflow-auto rounded-md bg-paper px-3 py-2 font-mono text-xs break-all whitespace-pre-wrap">{text}</pre>
        <p className="mt-3 text-xs text-soft">{url
          ? "Yamabiko listens until you stop it, or close the app. It adds the headers of this server, and logs in if the server asks, so the client needs neither. Other programs on this computer can use the address too."
          : "The client starts Yamabiko, and Yamabiko starts the server. Each conversation is a tape, in the list on the left."}</p>
      </div>
      <footer className="flex justify-end gap-2 px-5 pt-2 pb-5">
        {url && <Button onClick={() => { void stopListening(place); onClose(); }}>Stop listening</Button>}
        {url && <Button onClick={() => void bridge.copy(url).then(() => note("Copied"))}>Copy the address</Button>}
        <Button look="main" onClick={() => void bridge.copy(text).then(() => { note("Copied"); onClose(); })}>Copy</Button>
      </footer>
    </Modal>
  );
}

/** A server asks for something in the middle of a call. */
function Asked({ id, session, question }: { id: number; session: string; question: Question }) {
  const name = useApp((s) => s.projects.flatMap((p) => p.servers.map((x) => ({ path: p.path, name: x.name }))).find((p) => s.lives[keyOf(p)]?.session === session)?.name);
  const schema = question.schema ?? { type: "object", properties: {} };
  const [value, setValue] = useState<Dict>((start(schema, schema) as Dict | undefined) ?? {});
  const wrong = problems(schema, schema, value);
  return (
    <Modal title={`${name ?? "The server"} asks`} about={question.message} onClose={() => void reply(id, { action: "cancel" })}>
      <form onSubmit={(e) => { e.preventDefault(); void reply(id, { action: "accept", content: question.url ? undefined : value }); }}>
        <div className="max-h-[45vh] overflow-y-auto px-5 py-3">
          {question.url ? <><p className="words font-mono text-xs break-all">{question.url}</p><p className="mt-2 text-xs text-soft">The server chose this address. Read it before you open it.</p></> : <Form schema={schema} value={value} onChange={setValue} />}
          {wrong.length > 0 && <p className="mt-3 text-xs text-busy">{wrong.join(". ")}</p>}
        </div>
        <footer className="flex justify-end gap-2 px-5 pt-2 pb-5">
          <Button onClick={() => void reply(id, { action: "decline" })}>Decline</Button>
          {question.url ? <Button look="main" onClick={() => { void bridge.link(question.url ?? ""); void reply(id, { action: "accept" }); }}>Open it</Button> : <Button look="main" type="submit" disabled={wrong.length > 0}>Answer</Button>}
        </footer>
      </form>
    </Modal>
  );
}
