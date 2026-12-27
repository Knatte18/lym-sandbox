import { countWords } from "./count";

/**
 * Gives the n most frequent words of text with their counts,
 * highest count first and equal counts in alphabetical order.
 * Gives every word when text holds fewer than n distinct words.
 * n is a non-negative integer count and is not validated.
 */
export function topWords(text: string, n: number): [string, number][] {
  return [...countWords(text)]
    .sort(([wordA, countA], [wordB, countB]) => countB - countA || wordA.localeCompare(wordB, "en"))
    .slice(0, n);
}
