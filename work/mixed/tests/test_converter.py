"""Tests the Python length conversion against the shared unit file."""

import pytest

from lengths import convert, convert_all


@pytest.mark.parametrize("length, from_unit, to_unit, expected", [
    (2500, "mm", "m", 2.5),
    (3, "km", "m", 3000),
    (12, "in", "ft", 1),
    (1, "yd", "m", 0.9144),
    (1, "mi", "ft", 5280),
])
def test_converts_between_units_of_the_shared_file(length, from_unit, to_unit, expected):
    assert convert(length, from_unit, to_unit) == pytest.approx(expected)


def test_converts_a_list_of_lengths_in_the_same_order():
    assert convert_all([24, 6, 12], "in", "ft") == pytest.approx([2, 0.5, 1])
