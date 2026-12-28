# lym-sandbox

Sandbox repository for LoomYard, with code in every language LoomYard supports.
LoomYard's records stand in the repository `lym-sandbox-weft`.

The hub's anchor is `work/`, below the repository's root, so that case is tried too.
Each language has its own folder there, and `work/mixed` holds two languages:

- `work/go`: a small service in `services/api`, and the game Snake with its test player in `snake`, each a Go module.
- `work/dotnet`: pipe flow calculations in C#, with unit conversion, reporting and a regression harness,
  and in `roster` a program that makes and checks staff rosters.
- `work/python`: word counting, run with uv and pytest.
- `work/typescript`: word counting, run with npm and vitest.
- `work/rust`: word counting, a Cargo workspace with one crate.
- `work/mixed`: length conversion in C# and in Python side by side, with one unit file and one `tests` directory for both.

## .NET packages

`work/dotnet` and `work/mixed` each have a solution and a `Directory.Packages.props` of their own.
Package versions stand in that file, never in a project file.
After a change to a package or a project reference, run `dotnet restore` in the same folder
and commit the `packages.lock.json` files it changes.
Slow tests carry `[Category("Slow")]`.
