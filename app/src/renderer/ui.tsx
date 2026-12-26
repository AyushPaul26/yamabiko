// The small parts, in the way of shadcn/ui: Radix for how they behave, Tailwind for how they look.
import { cva, type VariantProps } from "class-variance-authority";
import { type ClassValue, clsx } from "clsx";
import { X } from "lucide-react";
import { Dialog as RadixDialog, DropdownMenu, Switch as RadixSwitch, Tabs as RadixTabs, Tooltip } from "radix-ui";
import type { ButtonHTMLAttributes, ReactNode, Ref } from "react";
import { Separator } from "react-resizable-panels";
import { twMerge } from "tailwind-merge";

export const cn = (...parts: ClassValue[]) => twMerge(clsx(parts));

const button = cva("inline-flex shrink-0 items-center justify-center gap-1.5 rounded-md font-medium whitespace-nowrap transition-colors disabled:pointer-events-none disabled:opacity-45 [&_svg]:size-3.5", {
  variants: {
    look: {
      main: "bg-ink text-paper hover:bg-ink/85",
      plain: "border border-line bg-sheet hover:bg-hover",
      quiet: "text-soft hover:bg-hover hover:text-ink",
      danger: "border border-line text-ember hover:bg-ember-wash",
    },
    size: { normal: "h-7 px-3", small: "h-6 px-2 text-xs", icon: "size-6" },
  },
  defaultVariants: { look: "plain", size: "normal" },
});

export function Button({ look, size, className, ...rest }: ButtonHTMLAttributes<HTMLButtonElement> & VariantProps<typeof button> & { ref?: Ref<HTMLButtonElement> }) {
  return <button type="button" className={cn(button({ look, size }), className)} {...rest} />;
}

/** A button with only a drawing. The label is what a screen reader says, and what appears over it. */
export function IconButton({ label, children, className, ...rest }: ButtonHTMLAttributes<HTMLButtonElement> & { label: string }) {
  return (
    <Tooltip.Root>
      <Tooltip.Trigger asChild>
        <Button look="quiet" size="icon" aria-label={label} className={className} {...rest}>{children}</Button>
      </Tooltip.Trigger>
      <Tooltip.Portal>
        <Tooltip.Content sideOffset={5} className="z-50 rounded-md bg-ink px-2 py-0.5 text-xs text-paper">{label}</Tooltip.Content>
      </Tooltip.Portal>
    </Tooltip.Root>
  );
}

export const field = "w-full rounded-md border border-line bg-paper px-2.5 py-1 placeholder:text-soft/60 focus:border-soft/60 focus:outline-none";

export function Tabs<T extends string>({ value, onChange, options, label }: { value: T; onChange: (value: T) => void; options: [T, ReactNode][]; label: string }) {
  return (
    <RadixTabs.Root value={value} onValueChange={(v) => onChange(v as T)}>
      <RadixTabs.List aria-label={label} className="inline-flex rounded-md bg-raised p-0.5">
        {options.map(([id, name]) => (
          <RadixTabs.Trigger key={id} value={id} className="rounded px-2.5 py-0.5 text-xs font-medium text-soft data-[state=active]:bg-paper data-[state=active]:text-ink">{name}</RadixTabs.Trigger>
        ))}
      </RadixTabs.List>
    </RadixTabs.Root>
  );
}

export function Switch({ checked, onChange, id, label }: { checked: boolean; onChange: (on: boolean) => void; id?: string; label?: string }) {
  return (
    <RadixSwitch.Root id={id} aria-label={label} checked={checked} onCheckedChange={onChange} className="relative h-4 w-7 shrink-0 rounded-full bg-raised transition-colors data-[state=checked]:bg-ink">
      <RadixSwitch.Thumb className="block size-3 translate-x-0.5 rounded-full bg-soft transition-transform data-[state=checked]:translate-x-3.5 data-[state=checked]:bg-paper" />
    </RadixSwitch.Root>
  );
}

export function Modal({ title, about, onClose, children, wide }: { title: string; about?: ReactNode; onClose: () => void; children: ReactNode; wide?: boolean }) {
  return (
    <RadixDialog.Root open onOpenChange={(open) => !open && onClose()}>
      <RadixDialog.Portal>
        <RadixDialog.Overlay className="no-drag fixed inset-0 z-40 bg-black/50" />
        <RadixDialog.Content aria-describedby={undefined} className={cn("no-drag fixed top-[12vh] left-1/2 z-40 flex max-h-[76vh] w-[460px] -translate-x-1/2 flex-col overflow-hidden rounded-xl border border-line bg-sheet shadow-2xl focus:outline-none", wide && "w-[600px]")}>
          <header className="flex items-start gap-3 px-5 pt-4 pb-2">
            <div className="min-w-0 flex-1">
              <RadixDialog.Title className="text-[15px] font-semibold">{title}</RadixDialog.Title>
              {about && <div className="words mt-0.5 text-soft">{about}</div>}
            </div>
            <RadixDialog.Close asChild><Button look="quiet" size="icon" aria-label="Close"><X /></Button></RadixDialog.Close>
          </header>
          {children}
        </RadixDialog.Content>
      </RadixDialog.Portal>
    </RadixDialog.Root>
  );
}

export function Menu({ trigger, children }: { trigger: ReactNode; children: ReactNode }) {
  return (
    <DropdownMenu.Root>
      <DropdownMenu.Trigger asChild>{trigger}</DropdownMenu.Trigger>
      <DropdownMenu.Portal>
        <DropdownMenu.Content align="start" sideOffset={4} className="no-drag z-50 min-w-48 rounded-lg border border-line bg-sheet p-1 shadow-xl">{children}</DropdownMenu.Content>
      </DropdownMenu.Portal>
    </DropdownMenu.Root>
  );
}
export function MenuItem({ onSelect, children, danger }: { onSelect: () => void; children: ReactNode; danger?: boolean }) {
  return <DropdownMenu.Item onSelect={onSelect} className={cn("flex cursor-default items-center gap-2 rounded-md px-2 py-1 outline-none data-[highlighted]:bg-hover [&_svg]:size-3.5 [&_svg]:text-soft", danger && "text-ember [&_svg]:text-ember")}>{children}</DropdownMenu.Item>;
}
export const MenuTitle = ({ children }: { children: ReactNode }) => <DropdownMenu.Label className="px-2 pt-1.5 pb-0.5 text-xs text-soft">{children}</DropdownMenu.Label>;
export const MenuLine = () => <DropdownMenu.Separator className="my-1 h-px bg-line" />;

export const Handle = ({ down }: { down?: boolean }) => (
  <Separator className={cn("relative bg-line transition-colors outline-none data-[separator=active]:bg-soft data-[separator=hover]:bg-soft", down ? "h-px" : "w-px")} />
);

export const Kbd = ({ children }: { children: ReactNode }) => <kbd className="font-sans text-xs tracking-wide text-soft">{children}</kbd>;

/** Says something that somebody has to look at. */
export const Problem = ({ children }: { children: ReactNode }) => (
  <div role="alert" className="words rounded-md bg-ember-wash px-3 py-2 break-words whitespace-pre-wrap text-ember">{children}</div>
);

export const Badge = ({ children, tone }: { children: ReactNode; tone?: "ember" | "good" }) => (
  <span className={cn("inline-flex items-center rounded-full bg-raised px-2 text-xs leading-5 text-soft", tone === "ember" && "bg-ember-wash text-ember", tone === "good" && "text-good")}>{children}</span>
);

export const Empty = ({ children }: { children: ReactNode }) => <div className="grid h-full place-items-center p-6 text-center text-soft">{children}</div>;

/** The head of the yamabiko. The mouth is red when it has something to say. */
export function Mark({ size = 20, className }: { size?: number; className?: string }) {
  return (
    <svg viewBox="30 50 452 412" width={size} height={size} aria-hidden className={className}>
      <mask id="mark"><rect width="512" height="512" fill="#fff" /><g fill="none" stroke="#000" strokeWidth="22" strokeLinecap="round"><path d="M178 352a78 78 0 0 1 156 0M134 352a122 122 0 0 1 244 0" /></g><circle cx="164" cy="196" r="17" /><circle cx="348" cy="196" r="17" /></mask>
      <path mask="url(#mark)" fill="currentColor" d="M150 68C171 68 184 86 196 110L208 134C216 150 236 154 256 154S296 150 304 134L316 110C328 86 341 68 362 68C386 68 398 92 406 118L468 368C480 418 456 444 410 444H102C56 444 32 418 44 368L106 118C114 92 126 68 150 68Z" />
      <circle cx="256" cy="352" r="38" fill="#E8452C" />
    </svg>
  );
}
