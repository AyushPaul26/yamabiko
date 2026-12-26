import { expect, test } from "vitest";
import type { Dict } from "../types";
import { choices, problems, resolve, shapeOf, start } from "./schema";

const order: Dict = {
  type: "object", required: ["items", "who"], $defs: { cup: { type: "object", required: ["tea"], properties: { tea: { type: "string" }, cups: { type: "integer", minimum: 1, default: 1 } } } },
  properties: {
    items: { type: "array", minItems: 1, items: { $ref: "#/$defs/cup" } }, who: { type: "string" },
    note: { anyOf: [{ type: "string" }, { type: "null" }], description: "for the kitchen" }, size: { enum: ["s", "l"] },
  },
};

test("a form starts with the defaults and with what has to be there", () => {
  expect(start(order, order)).toEqual({ items: [{ cups: 1 }] });
});

test("what is missing or wrong is said, with its place", () => {
  expect(problems(order, order, { items: [{ cups: 0.5 }], size: "m" })).toEqual([
    "who is missing", "items[0].tea is missing", "items[0].cups has to be a whole number", "items[0].cups has to be at least 1", "size is not one of the choices",
  ]);
  expect(problems(order, order, { items: [{ tea: "sencha" }], who: "" })).toEqual([]);
});

test("a value or null is only the value", () => {
  const note = resolve(order, (order.properties as Dict).note);
  expect(shapeOf(note)).toBe("text");
  expect(note.description).toBe("for the kitchen");
});

test("a schema that points to itself ends", () => {
  const tree: Dict = { $ref: "#/$defs/a", $defs: { a: { $ref: "#/$defs/a" } } };
  expect(shapeOf(resolve(tree, tree))).toBe("json");
  const deep: Dict = { type: "object", required: ["next"], properties: { next: { $ref: "#" } } };
  expect(JSON.stringify(start(deep, deep)).length).toBeLessThan(200);
});

test("what a form cannot show is written as JSON", () => {
  for (const schema of [{}, { type: ["string", "number"] }, { type: "object" }, { type: "array" }, { anyOf: [{ type: "string" }, { type: "number" }] }] as Dict[]) {
    expect(shapeOf(resolve(schema, schema))).toBe("json");
  }
});

test("a choice can have a name", () => {
  expect(choices({ oneOf: [{ const: "g", title: "Green" }] })).toEqual([{ value: "g", label: "Green" }]);
});
