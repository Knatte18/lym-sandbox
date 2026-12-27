//! Counts the words of plain text.
//! Words are split by the Unicode rules for word boundaries, and upper and lower case count as the same word.

use std::cmp::Reverse;
use std::collections::BTreeMap;

use unicode_segmentation::UnicodeSegmentation;

/// Returns how many times each word occurs in `text`, with the words in lower case.
pub fn word_frequencies(text: &str) -> BTreeMap<String, usize> {
    let mut frequencies = BTreeMap::new();
    for word in text.unicode_words() {
        *frequencies.entry(word.to_lowercase()).or_insert(0) += 1;
    }
    frequencies
}

/// Returns the `limit` most frequent words of `text` with their counts, the most frequent first.
/// Words with the same count stand in the order of their Unicode code points.
pub fn most_common_words(text: &str, limit: usize) -> Vec<(String, usize)> {
    let mut words: Vec<_> = word_frequencies(text).into_iter().collect();
    words.sort_by_key(|(_, count)| Reverse(*count));
    words.truncate(limit);
    words
}
