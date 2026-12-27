import pytest

from tally.words import WordTally, average_word_length, most_common, word_count, word_frequencies


@pytest.mark.parametrize("call", [
    word_count,
    lambda text: WordTally(text).count(),
], ids=["function", "method"])
@pytest.mark.parametrize("text, expected", [
    ("", 0),
    ("   \n\t ", 0),
    ("one", 1),
    ("the cat  sat\non the\tmat", 6),
    ("a -- b", 2),
    ("... !?", 0),
])
def test_word_count_counts_words(call, text, expected):
    assert call(text) == expected


@pytest.mark.parametrize("call", [
    word_frequencies,
    lambda text: WordTally(text).word_frequencies(),
], ids=["function", "method"])
@pytest.mark.parametrize("text, expected", [
    ("", {}),
    ("The cat saw the CAT", {"the": 2, "cat": 2, "saw": 1}),
    ("end. end", {"end": 2}),
    ("(quoted) \"word\" ...", {"quoted": 1, "word": 1}),
    ("Don't e-mail 'don't'", {"don't": 2, "e-mail": 1}),
    ("Straße STRASSE", {"strasse": 2}),
])
def test_word_frequencies_maps_case_folded_words_to_counts(call, text, expected):
    assert call(text) == expected


@pytest.mark.parametrize("call", [
    average_word_length,
    lambda text: WordTally(text).average_word_length(),
], ids=["function", "method"])
@pytest.mark.parametrize("text, expected", [
    ("", 0.0),
    ("... !?", 0.0),
    ("cat", 3.0),
    ("a bb cccc", 7 / 3),
    ("Hi, there! -- (you)", 10 / 3),
])
def test_average_word_length_averages_characters_per_stripped_word(call, text, expected):
    assert call(text) == pytest.approx(expected)


@pytest.mark.parametrize("call", [
    most_common,
    lambda text, n, skip_stopwords, min_count: WordTally(text).most_common(
        n, skip_stopwords=skip_stopwords, min_count=min_count
    ),
], ids=["function", "method"])
@pytest.mark.parametrize("text, n, skip_stopwords, min_count, expected", [
    ("a b a c b a", 2, False, 1, [("a", 3), ("b", 2)]),
    ("x y Y z", 5, False, 1, [("y", 2), ("x", 1), ("z", 1)]),
    ("b a", 1, False, 1, [("b", 1)]),
    ("a a", 0, False, 1, []),
    ("", 3, False, 1, []),
    ("Hi, hi! hi", 1, False, 1, [("hi", 3)]),
    ("The cat and the dog of the house", 2, True, 1, [("cat", 1), ("dog", 1)]),
    ("The cat and the dog of the house", 5, True, 1, [("cat", 1), ("dog", 1), ("house", 1)]),
    ("the a of", 3, True, 1, []),
    ("a b a c b a", 5, False, 2, [("a", 3), ("b", 2)]),
    ("The cat the cat dog of the", 5, True, 2, [("cat", 2)]),
    ("a b a c b a c d", 1, False, 2, [("a", 3)]),
    ("a b a", 3, False, 3, []),
])
def test_most_common_lists_top_words_by_count_then_first_occurrence(
    call, text, n, skip_stopwords, min_count, expected
):
    assert call(text, n, skip_stopwords=skip_stopwords, min_count=min_count) == expected


@pytest.mark.parametrize("text, expected", [
    ("", []),
    ("Cat cat. CAT!", ["cat"]),
    ("the b the a", ["the", "b", "a"]),
])
def test_unique_words_lists_distinct_words_in_first_occurrence_order(text, expected):
    assert WordTally(text).unique_words() == expected


def test_word_tally_answers_repeated_calls_from_one_text():
    tally = WordTally("b a b")
    assert tally.most_common(1, skip_stopwords=True) == [("b", 2)]
    assert tally.word_frequencies() == {"b": 2, "a": 1}
    assert tally.count() == 3
