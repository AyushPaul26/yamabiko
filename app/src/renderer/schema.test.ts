import { expect, test } from "vitest";
import type { Dict } from "../types";
import { read, write } from "../json";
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

test("exclusive limits warn at equality and beyond, including exact long integers", () => {
  const schema: Dict = { type: "number", exclusiveMinimum: 0, exclusiveMaximum: 10 };
  expect(problems(schema, schema, 0)).toEqual(["This has to be more than 0"]);
  expect(problems(schema, schema, -1)).toEqual(["This has to be more than 0"]);
  expect(problems(schema, schema, 10)).toEqual(["This has to be less than 10"]);
  expect(problems(schema, schema, 11)).toEqual(["This has to be less than 10"]);
  expect(problems(schema, schema, 0.5)).toEqual([]);
  const large: Dict = { type: "integer", exclusiveMinimum: 9007199254740993n, exclusiveMaximum: 9007199254740995n };
  expect(problems(large, large, 9007199254740993n)).toEqual(["This has to be more than 9007199254740993"]);
  expect(problems(large, large, 9007199254740995n)).toEqual(["This has to be less than 9007199254740995"]);
  expect(problems(large, large, 9007199254740994n)).toEqual([]);
});

test("multiples use decimal values rather than floating point division", () => {
  for (const [step, value] of [[0.1, 0.3], [0.1, -0.3], [0.5, 0], [1e-7, 3e-7], [1e-300, 3e-300]] as const) {
    const schema: Dict = { type: "number", multipleOf: step };
    expect(problems(schema, schema, value)).toEqual([]);
  }
  for (const [step, value] of [[0.5, 0.7], [0.1, 0.30000000000000004], [1e-7, 3.1e-7], [2, 9007199254740991]] as const) {
    const schema: Dict = { type: "number", multipleOf: step };
    expect(problems(schema, schema, value)).toEqual([`This has to be a multiple of ${step}`]);
  }
});

test("multiples preserve bigint precision and report the field path", () => {
  const schema: Dict = { type: "object", properties: { count: { type: "integer", multipleOf: 2 } } };
  expect(problems(schema, schema, { count: 9007199254740993n })).toEqual(["count has to be a multiple of 2"]);
  expect(problems(schema, schema, { count: 9007199254740994n })).toEqual([]);
  const fractional: Dict = { type: "number", multipleOf: 0.3 };
  expect(problems(fractional, fractional, 9007199254740993n)).toEqual([]);
  expect(problems(fractional, fractional, 9007199254740994n)).toEqual(["This has to be a multiple of 0.3"]);
  const large: Dict = { type: "integer", multipleOf: 9007199254740993n };
  expect(problems(large, large, 18014398509481986n)).toEqual([]);
  expect(problems(large, large, 18014398509481987n)).toEqual(["This has to be a multiple of 9007199254740993"]);
});

test("warnings do not change the numbers read from JSON", () => {
  const schema = read('{"type":"object","properties":{"count":{"type":"integer","multipleOf":2},"ratio":{"type":"number","exclusiveMinimum":0}}}') as Dict;
  const json = '{"count":9007199254740993,"ratio":0}';
  const value = read(json) as Dict;
  expect(problems(schema, schema, value)).toEqual(["count has to be a multiple of 2", "ratio has to be more than 0"]);
  expect(write(value)).toBe(json);
});

test("unusable multipleOf constraints do not throw", () => {
  for (const multipleOf of [0, -1, true, "2", null]) {
    const schema: Dict = { type: "number", multipleOf };
    expect(problems(schema, schema, 3)).toEqual([]);
  }
});
