import { describe, expect, it } from "vitest";

import { splitWords } from "./words";

describe("splitWords", () => {
  it("lower-cases words and drops punctuation", () => {
    expect(splitWords("The cat, the HAT.")).toEqual(["the", "cat", "the", "hat"]);
  });

  it("gives no words for blank text", () => {
    expect(splitWords("  ")).toEqual([]);
  });
});
