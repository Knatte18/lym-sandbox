"""Converts lengths between the units of the shared unit file."""

import json
from pathlib import Path

_UNIT_FILE = Path(__file__).parents[2] / "data" / "metres_per_unit.json"
_METRES_PER_UNIT: dict[str, float] = json.loads(_UNIT_FILE.read_text(encoding="utf-8"))


def convert(length: float, from_unit: str, to_unit: str) -> float:
    """
    Returns a length given in one unit as a number of another unit.
    Both symbols must stand in the shared unit file.
    """
    return length * _METRES_PER_UNIT[from_unit] / _METRES_PER_UNIT[to_unit]


def convert_all(lengths: list[float], from_unit: str, to_unit: str) -> list[float]:
    """
    Returns lengths given in one unit as numbers of another unit, in the same order.
    Both symbols must stand in the shared unit file.
    """
    return [convert(length, from_unit, to_unit) for length in lengths]
