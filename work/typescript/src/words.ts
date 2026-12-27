/** Splits text into lower-case words, dropping punctuation. */
export function splitWords(text: string): string[] {
  return text.toLowerCase().match(/[\p{L}\p{N}']+/gu) ?? [];
}
