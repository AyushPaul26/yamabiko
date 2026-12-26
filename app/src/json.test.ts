import { expect, test } from "vitest";
import { read, write } from "./json";

test("a number stays the same, also a big one", () => {
  const text = '{"id":1234567890123456789,"low":-9007199254740993,"list":[1,2.5,12345678901234567890],"text":"1234567890123456789"}';
  expect(write(read(text))).toBe(text);
  expect(read('{"n":9007199254740991}')).toEqual({ n: 9007199254740991 });
  expect((read('{"n":9007199254740993}') as { n: bigint }).n).toBe(9007199254740993n);
});
