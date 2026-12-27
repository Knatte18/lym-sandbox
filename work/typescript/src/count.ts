import { splitWords } from "./words";

/** Counts how often each word occurs in text. */
export function countWords(text: string): Map<string, number> {
  const counts = new Map<string, number>();
  for (const word of splitWords(text)) {
    counts.set(word, (counts.get(word) ?? 0) + 1);
  }
  return counts;
}
