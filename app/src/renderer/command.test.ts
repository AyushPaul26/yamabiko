import { expect, test } from "vitest";
import { join, pasted, split } from "./command";

test("a line is cut as a shell does, and goes back", () => {
  const parts = ["npx", "-y", "a b", "", 'say "hi"', "C:\\tea"];
  expect(split(`npx -y "a b" '' "say \\"hi\\"" C:\\tea`)).toEqual(parts);
  expect(split(join(parts))).toEqual(parts);
  expect(split("  ")).toEqual([]);
});

test("what a README says to paste is a server", () => {
  const tea = { name: "tea", command: "npx", args: ["tea"] };
  expect(pasted('{"mcpServers":{"tea":{"command":"npx","args":["tea"]}}}')).toEqual(tea);
  expect(pasted('"tea": {"command":"npx","args":["tea"]}')).toEqual(tea);
  expect(pasted("npx tea")).toBeNull();
  expect(pasted('{"a":1}')).toBeNull();
});
