import { existsSync, readFileSync, renameSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { app, safeStorage } from "electron";

/** The values for ${NAME}, by the path of the project. */
export type Kept = Record<string, Record<string, string>>;
const file = () => join(app.getPath("userData"), "variables");

/** Encrypted with a key from the keychain. The page only gets the names. */
export function read(): Kept {
  try {
    if (existsSync(file())) return JSON.parse(safeStorage.decryptString(readFileSync(file()))) as Kept;
  } catch {
    // The keychain changed, so they have to be asked for again.
  }
  return {};
}

export function set(path: string, name: string, value: string | null) {
  if (!safeStorage.isEncryptionAvailable()) throw new Error("This computer has no safe place for a secret. Set it in the environment instead");
  const all = read();
  const { [name]: _was, ...rest } = all[path] ?? {};
  all[path] = value === null ? rest : { ...rest, [name]: value };
  // First beside it. If the disk is full, the ones from before are still there.
  writeFileSync(`${file()}.new`, safeStorage.encryptString(JSON.stringify(all)), { mode: 0o600 });
  renameSync(`${file()}.new`, file());
}
