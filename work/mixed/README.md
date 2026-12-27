# lym-mixed

Length conversion in C# and in Python, side by side.
Both read their units from `data/metres_per_unit.json`, and the tests of both stand in `tests`.

```sh
dotnet test LymMixed.sln
uv run --locked pytest
```
