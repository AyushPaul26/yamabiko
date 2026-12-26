import { Command } from "cmdk";
import { Dialog } from "radix-ui";
import { kinds } from "./Explorer";
import { command, idOf, KINDS, keyOf, openItem, openServer, openTape, useApp } from "./state";

const commands: [string, string][] = [
  ["addServer", "Add a server"], ["newProject", "New project"], ["openProject", "Open a project"], ["openTape", "Open a tape"], ["saveTape", "Save the tape"],
  ["connect", "Connect or disconnect"], ["refresh", "Ask for everything again"], ["listen", "Listen to another client"], ["console", "Show or hide the console"], ["theme:dark", "Dark"], ["theme:light", "Light"], ["theme:system", "Look as the system"],
];
const row = "flex cursor-default items-center gap-2.5 rounded-md px-3 py-1.5 data-[selected=true]:bg-raised [&_svg]:size-3.5 [&_svg]:text-soft";
const group = "[&_[cmdk-group-heading]]:px-3 [&_[cmdk-group-heading]]:pt-2 [&_[cmdk-group-heading]]:pb-1 [&_[cmdk-group-heading]]:text-xs [&_[cmdk-group-heading]]:text-soft";

export function Palette() {
  const { palette, projects, lives, kept } = useApp();
  if (!palette) return null;
  const go = (what: () => unknown) => () => { useApp.setState({ palette: false }); what(); };
  const places = projects.flatMap((p) => p.servers.map((s) => ({ path: p.path, name: s.name, project: p.name })));
  return (
    <Dialog.Root open onOpenChange={(palette) => useApp.setState({ palette })}>
      <Dialog.Portal>
        <Dialog.Overlay className="no-drag fixed inset-0 z-50 bg-black/40" />
        <Dialog.Content aria-describedby={undefined} className="no-drag fixed top-[14vh] left-1/2 z-50 w-[560px] -translate-x-1/2 overflow-hidden rounded-xl border border-line bg-sheet shadow-2xl">
          <Dialog.Title className="sr-only">Go to anything</Dialog.Title>
          <Command loop>
            <Command.Input autoFocus placeholder="Go to anything" className="w-full border-b border-line bg-transparent px-4 py-3 text-[15px] focus:outline-none" />
            <Command.List className="max-h-[50vh] overflow-y-auto p-1.5">
              <Command.Empty className="p-6 text-center text-soft">There is nothing like that.</Command.Empty>
              {places.map((p) => KINDS.map((kind) => {
                const items = lives[keyOf(p)]?.items[kind];
                const Icon = kinds[kind].icon;
                return items?.length ? (
                  <Command.Group key={keyOf(p) + kind} heading={`${kinds[kind].title} of ${p.name}`} className={group}>
                    {items.map((i) => <Command.Item key={idOf(kind, i)} value={`${p.name} ${idOf(kind, i)} ${i.title ?? ""} ${p.path}`} onSelect={go(() => openItem(p, kind, i))} className={row}><Icon />{i.title ?? i.name}<span className="ml-auto truncate font-mono text-xs text-soft">{idOf(kind, i)}</span></Command.Item>)}
                  </Command.Group>
                ) : null;
              }))}
              <Command.Group heading="Servers" className={group}>{places.map((p) => <Command.Item key={keyOf(p)} value={`server ${p.name} ${p.path}`} onSelect={go(() => openServer(p))} className={row}>{p.name}<span className="ml-auto text-xs text-soft">{p.project}</span></Command.Item>)}</Command.Group>
              <Command.Group heading="Do" className={group}>{commands.map(([id, name]) => <Command.Item key={id} value={`do ${name}`} onSelect={go(() => command(id))} className={row}>{name}</Command.Item>)}</Command.Group>
              {kept.length > 0 && <Command.Group heading="Tapes" className={group}>{kept.slice(0, 20).map((k) => <Command.Item key={k.path} value={`tape ${k.name} ${k.path}`} onSelect={go(() => openTape(k.path))} className={row}>{k.name}<span className="ml-auto text-xs text-soft">{new Date(k.at).toLocaleString()}</span></Command.Item>)}</Command.Group>}
            </Command.List>
          </Command>
        </Dialog.Content>
      </Dialog.Portal>
    </Dialog.Root>
  );
}
