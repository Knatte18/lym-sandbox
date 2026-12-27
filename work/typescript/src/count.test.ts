import { describe, expect, it } from "vitest";

import { countWords } from "./count";

describe("countWords", () => {
  it("counts each word regardless of case", () => {
    expect(countWords("A a b")).toEqual(new Map([["a", 2], ["b", 1]]));
  });
});
