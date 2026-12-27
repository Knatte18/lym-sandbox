# lym-sandbox

Sandbox repository for LoomYard, with code in every language LoomYard supports.
LoomYard's records stand in the repository `lym-sandbox-weft`.

The hub's anchor is `work/`, below the repository's root, so that case is tried too.
Each language has its own folder there:

- `work/go`: a small service in `services/api`, and the game Snake with its test player in `snake`, each a Go module.
- `work/dotnet`: pipe flow calculations in C#, with unit conversion, reporting and a regression harness.
- `work/python`: word counting, run with uv and pytest.
- `work/typescript`: word counting, run with npm and vitest.

## .NET packages

Package versions stand in `work/dotnet/Directory.Packages.props`, never in a project file.
After a change to a package or a project reference, run `dotnet restore` in `work/dotnet`
and commit the `packages.lock.json` files it changes.
Slow tests carry `[Category("Slow")]`.
