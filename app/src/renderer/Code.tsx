import * as monaco from "monaco-editor/editor/editor.api";
import "monaco-editor/features/bracketMatching/register";
import "monaco-editor/features/clipboard/register";
import "monaco-editor/features/find/register";
import "monaco-editor/features/folding/register";
import "monaco-editor/features/format/register";
import "monaco-editor/features/hover/register";
import "monaco-editor/features/multicursor/register";
import "monaco-editor/features/suggest/register";
import { jsonDefaults } from "monaco-editor/languages/features/json/register";
import EditorWorker from "monaco-editor/editor/editor.worker?worker";
import JsonWorker from "monaco-editor/language/json/json.worker?worker";
import { useEffect, useRef } from "react";
import { read, write } from "../json";
import type { Dict } from "../types";
import { isDark } from "./state";

self.MonacoEnvironment = { getWorker: (_, label) => (label === "json" ? new JsonWorker() : new EditorWorker()) };

const look = (base: "vs" | "vs-dark", ink: string, paper: string, soft: string, key: string, text: string, other: string): monaco.editor.IStandaloneThemeData => ({
  base, inherit: true,
  rules: [
    { token: "", foreground: ink }, { token: "string.key.json", foreground: key }, { token: "string.value.json", foreground: text },
    { token: "number.json", foreground: other }, { token: "keyword.json", foreground: other }, { token: "delimiter", foreground: soft },
  ],
  colors: { "editor.background": `#${paper}`, "editorLineNumber.foreground": `#${soft}70`, "editorLineNumber.activeForeground": `#${soft}`, "editor.lineHighlightBorder": "#00000000", "editorGutter.background": `#${paper}`, "focusBorder": "#00000000" },
});
monaco.editor.defineTheme("yamabiko-dark", look("vs-dark", "ecebe8", "0c0c0e", "98969b", "8fb4e8", "6fcf9f", "e5b45c"));
monaco.editor.defineTheme("yamabiko-light", look("vs", "17181b", "ffffff", "65635e", "2f5d9b", "1d6b4a", "8f5a08"));
const paint = () => monaco.editor.setTheme(isDark() ? "yamabiko-dark" : "yamabiko-light");
window.addEventListener("theme", paint);
matchMedia("(prefers-color-scheme: dark)").addEventListener("change", paint);

let count = 0;
const schemas = new Map<string, Dict>();
const teach = () => jsonDefaults.setDiagnosticsOptions({
  validate: true, enableSchemaRequest: false, schemaValidation: "warning",
  schemas: [...schemas].map(([uri, schema]) => ({ uri: `${uri}.schema`, fileMatch: [uri], schema })),
});

const plain = (text: string) => { try { return write(read(text)); } catch { return text; } };

/** JSON, to write or only to read. With a schema, it completes the names and marks what does not fit. */
export function Code({ value, onChange, schema, label }: { value: string; onChange?: (text: string) => void; schema?: Dict; label: string }) {
  const place = useRef<HTMLDivElement>(null);
  const editor = useRef<monaco.editor.IStandaloneCodeEditor>(null);
  const change = useRef(onChange);
  change.current = onChange;
  const only = !onChange;

  useEffect(() => {
    if (!place.current) return;
    paint();
    const uri = `inmemory://yamabiko/${++count}.json`;
    if (schema) { schemas.set(uri, schema); teach(); }
    const model = monaco.editor.createModel(value, "json", monaco.Uri.parse(uri));
    const made = monaco.editor.create(place.current, {
      model, readOnly: only, ariaLabel: label, automaticLayout: true, minimap: { enabled: false }, fontFamily: "Geist Mono Variable", fontSize: 12, lineHeight: 19,
      lineNumbers: only ? "off" : "on", lineNumbersMinChars: 3, folding: true, glyphMargin: false, scrollBeyondLastLine: false, renderLineHighlight: "none", wordWrap: "on",
      overviewRulerLanes: 0, padding: { top: 10, bottom: 10 }, tabSize: 2, contextmenu: false, fixedOverflowWidgets: true, scrollbar: { verticalScrollbarSize: 8, horizontalScrollbarSize: 8 },
      stickyScroll: { enabled: false }, occurrencesHighlight: "off", domReadOnly: only,
      autoClosingOvertype: "always", acceptSuggestionOnCommitCharacter: false,
    });
    editor.current = made;
    const listen = model.onDidChangeContent(() => change.current?.(model.getValue()));
    return () => { listen.dispose(); made.dispose(); model.dispose(); if (schemas.delete(uri)) teach(); };
    // The text goes in by the effect below, so that writing does not make another editor.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [schema, only, label]);

  useEffect(() => {
    const model = editor.current?.getModel();
    // What was just written comes back in another layout. To set it again would move the cursor under the hand.
    if (model && model.getValue() !== value && plain(model.getValue()) !== plain(value)) model.setValue(value);
  }, [value]);

  return <div ref={place} className="h-full min-h-0 w-full" data-code={label} />;
}
