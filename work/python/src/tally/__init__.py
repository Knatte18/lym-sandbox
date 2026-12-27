"""
Word counts and frequencies for plain text.

A word is a whitespace-separated token, compared case-insensitively,
with the punctuation at its edges stripped.
Punctuation inside a token stays, so "don't" is one word;
a token of punctuation alone is no word.
"""

from tally.words import WordTally, average_word_length, most_common, word_count, word_frequencies

__all__ = ["WordTally", "average_word_length", "most_common", "word_count", "word_frequencies"]
