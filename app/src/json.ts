// JSON that keeps big numbers. A number of 19 digits, as many ids are, does not fit in a number of
// JavaScript, and would change without a word. So it is a bigint here, and is written as it came.

type Reviver = (this: unknown, key: string, value: unknown, context?: { source?: string }) => unknown;
const raw = (JSON as unknown as { rawJSON(text: string): unknown }).rawJSON;

const keep: Reviver = (_, value, context) =>
  typeof value === "number" && !Number.isSafeInteger(value) && /^-?\d+$/.test(context?.source ?? "") ? BigInt(context?.source ?? 0) : value;

export const read = (text: string): unknown => (/\d{16}/.test(text) ? JSON.parse(text, keep) : JSON.parse(text));

export const write = (value: unknown, space?: number): string =>
  JSON.stringify(value, (_, v: unknown) => (typeof v === "bigint" ? raw(String(v)) : v), space);
