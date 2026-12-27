import { describe, expect, it } from "vitest";

import { topWords } from "./top";

describe("topWords", () => {
  it.each([
    {
      name: "orders by count, highest first",
      text: "b a b c b a",
      n: 3,
      expected: [["b", 3], ["a", 2], ["c", 1]],
    },
    {
      name: "orders equal counts alphabetically",
      text: "pear apple fig apple pear fig",
      n: 3,
      expected: [["apple", 2], ["fig", 2], ["pear", 2]],
    },
    {
      name: "orders equal counts of accented words alphabetically",
      text: "zebra éclair",
      n: 2,
      expected: [["éclair", 1], ["zebra", 1]],
    },
    {
      name: "keeps only the n most frequent",
      text: "z z z y y x w",
      n: 2,
      expected: [["z", 3], ["y", 2]],
    },
    {
      name: "gives every word when n exceeds the distinct words",
      text: "One two ONE",
      n: 5,
      expected: [["one", 2], ["two", 1]],
    },
    {
      name: "gives no words for blank text",
      text: "  ",
      n: 3,
      expected: [],
    },
  ])("$name", ({ text, n, expected }) => {
    expect(topWords(text, n)).toEqual(expected);
  });
});
