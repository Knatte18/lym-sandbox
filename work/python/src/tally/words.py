"""
Counting over the words of a text, as a class over one text and as module functions.

A word is a whitespace-separated token, compared case-insensitively,
with the punctuation at its edges stripped.
Punctuation inside a token stays, so "don't" is one word;
a token of punctuation alone is no word.
"""

# Python packages
import string
from collections import Counter

# Local packages
from tally.stopwords import is_stopword


class WordTally:
    """
    The words of one text, split once and counted on demand.

    Instance variables:
        _words: the text's case-folded, edge-stripped words, in text order.
    """

    def __init__(self, text: str) -> None:
        stripped_tokens = (token.strip(string.punctuation) for token in text.casefold().split())
        self._words = [token for token in stripped_tokens if token]

    def count(self) -> int:
        """
        Count the words in the text.

        Returns 0 for a text with no words, such as an empty, whitespace-only or punctuation-only text.
        """
        return len(self._words)

    def word_frequencies(self) -> dict[str, int]:
        """
        Map each distinct word of the text to how often it occurs.

        Returns a dict keyed by case-folded word, in order of each word's first occurrence.
        """
        return dict(Counter(self._words))

    def unique_words(self) -> list[str]:
        """
        List the distinct words of the text.

        Returns the distinct case-folded words in order of first occurrence, and an empty list for a text with no words.
        """
        return list(dict.fromkeys(self._words))

    def average_word_length(self) -> float:
        """
        Compute the mean number of characters per word of the text.

        Lengths are those of the case-folded words with their edge punctuation stripped,
        so "Hi," counts 2 characters.
        Returns 0.0 for a text with no words.
        """
        if not self._words:
            return 0.0
        return sum(len(word) for word in self._words) / len(self._words)

    def most_common(self, n: int, *, skip_stopwords: bool = False, min_count: int = 1) -> list[tuple[str, int]]:
        """
        List the n most frequent words of the text with their counts.

        With skip_stopwords, English stopwords such as "the" and "of" are left out before counting,
        so the list holds the text's content words.
        Words with a count below min_count are left out before the list is capped at n.

        Returns at most n (word, count) pairs, highest count first;
        words with equal counts keep the order of their first occurrence.
        """
        words = self._words
        if skip_stopwords:
            words = [word for word in words if not is_stopword(word)]
        return [(word, count) for word, count in Counter(words).most_common(n) if count >= min_count]


def word_count(text: str) -> int:
    """
    Count the words in a text.

    Returns 0 for a text with no words, such as an empty, whitespace-only or punctuation-only text.
    """
    return WordTally(text).count()


def word_frequencies(text: str) -> dict[str, int]:
    """
    Map each distinct word of a text to how often it occurs.

    Returns a dict keyed by case-folded word, in order of each word's first occurrence.
    """
    return WordTally(text).word_frequencies()


def average_word_length(text: str) -> float:
    """
    Compute the mean number of characters per word of a text.

    Lengths are those of the case-folded words with their edge punctuation stripped,
    so "Hi," counts 2 characters.
    Returns 0.0 for a text with no words.
    """
    return WordTally(text).average_word_length()


def most_common(text: str, n: int, *, skip_stopwords: bool = False, min_count: int = 1) -> list[tuple[str, int]]:
    """
    List the n most frequent words of a text with their counts.

    With skip_stopwords, English stopwords such as "the" and "of" are left out before counting,
    so the list holds the text's content words.
    Words with a count below min_count are left out before the list is capped at n.

    Returns at most n (word, count) pairs, highest count first;
    words with equal counts keep the order of their first occurrence.
    """
    return WordTally(text).most_common(n, skip_stopwords=skip_stopwords, min_count=min_count)
