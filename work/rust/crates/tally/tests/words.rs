//! Tests how words are split, counted and ranked.

use tally::{most_common_words, word_frequencies};

/// Expected words with their counts, in the expected order.
type WordCounts = &'static [(&'static str, usize)];

#[test]
fn counts_words_without_regard_to_case_or_punctuation() {
    let cases: [(&str, &str, WordCounts); 4] = [
        ("empty", "", &[]),
        ("only punctuation", "... !?", &[]),
        (
            "mixed case",
            "The cat saw the CAT.",
            &[("cat", 2), ("saw", 1), ("the", 2)],
        ),
        (
            "apostrophe and accent",
            "Don't, don't! Été",
            &[("don't", 2), ("été", 1)],
        ),
    ];
    for (name, text, want) in cases {
        let got = word_frequencies(text);
        let got: Vec<_> = got
            .iter()
            .map(|(word, count)| (word.as_str(), *count))
            .collect();
        assert_eq!(got, want, "{name}");
    }
}

#[test]
fn ranks_words_by_count_then_code_point() {
    let cases: [(&str, usize, WordCounts); 3] = [
        ("limit cuts the list", 2, &[("b", 3), ("a", 2)]),
        (
            "limit above the number of words",
            9,
            &[("b", 3), ("a", 2), ("c", 2), ("d", 1)],
        ),
        ("limit of zero", 0, &[]),
    ];
    for (name, limit, want) in cases {
        let got = most_common_words("d c b a b c a b", limit);
        let got: Vec<_> = got
            .iter()
            .map(|(word, count)| (word.as_str(), *count))
            .collect();
        assert_eq!(got, want, "{name}");
    }
}
