"""
English stopwords: the function words that carry little content of their own.

Every stopword is case-folded, so a word is checked against the set after case-folding.
"""

ENGLISH_STOPWORDS = frozenset({
    "a", "about", "after", "all", "also", "am", "an", "and", "any", "are", "as", "at",
    "be", "because", "been", "before", "being", "but", "by",
    "can", "could",
    "did", "do", "does", "doing",
    "each",
    "for", "from",
    "had", "has", "have", "having", "he", "her", "here", "hers", "him", "his", "how",
    "i", "if", "in", "into", "is", "it", "its",
    "just",
    "me", "more", "most", "my",
    "no", "nor", "not",
    "of", "off", "on", "only", "or", "other", "our", "ours", "out", "over",
    "same", "she", "should", "so", "some", "such",
    "than", "that", "the", "their", "theirs", "them", "then", "there", "these", "they", "this", "those",
    "through", "to", "too",
    "under", "until", "up",
    "very",
    "was", "we", "were", "what", "when", "where", "which", "while", "who", "whom", "why", "will", "with",
    "would",
    "you", "your", "yours",
})


def is_stopword(word: str) -> bool:
    """
    Tell whether a case-folded word is an English stopword.

    The word must already be case-folded: "The" is no stopword, "the" is.
    """
    return word in ENGLISH_STOPWORDS
