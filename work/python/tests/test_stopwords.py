import pytest

from tally.stopwords import is_stopword


@pytest.mark.parametrize("word, expected", [
    ("the", True),
    ("a", True),
    ("an", True),
    ("and", True),
    ("of", True),
    ("to", True),
    ("in", True),
    ("is", True),
    ("cat", False),
    ("theory", False),
    ("", False),
    ("The", False),
])
def test_is_stopword_tells_case_folded_stopwords_from_other_words(word, expected):
    assert is_stopword(word) is expected
