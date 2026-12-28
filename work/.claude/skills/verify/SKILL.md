---
name: verify
description: How to build and run the roster program in dotnet/roster, read what it prints, and stop it. Use to see a change to the roster program work for real.
---

# Verify the roster program

Run every command in the folder that holds `dotnet/`.

## Build

```sh
dotnet build -c Release dotnet/roster/src/LymCsharp.Roster -p:UseSharedCompilation=false /nr:false
```

## Start

Make a roster, then check the file it saved:

```sh
dotnet run --no-build -c Release --project dotnet/roster/src/LymCsharp.Roster -- simple dotnet/roster/cases/mini.json dotnet/roster/out/mini.json
dotnet run --no-build -c Release --project dotnet/roster/src/LymCsharp.Roster -- check dotnet/roster/cases/mini.json dotnet/roster/out/mini.json
```

Save rosters only under `dotnet/roster/out/`, which git ignores, never under `dotnet/roster/cases/`.

## Read the result

- `simple` prints the table, each person's counts beside their shares, the points per kind of wish,
  the broken holiday days and the missed wishes, and last the path it saved to.
- `check` prints the broken hard rules, or that every one is kept, and then the points and the missed wishes.
- `echo $?` right after a command shows its exit code:
  0 for a roster that keeps every hard rule, 1 for no roster or a broken hard rule, 2 for input that cannot be read.
- Problems that stop a command go to standard error.

For `mini`, `simple` gives 18 points, all for single days.
To see a broken rule named, change a saved roster by hand and run `check` on it:
in `dotnet/roster/out/mini.json`, moving Bo from the day shift on `W1-Thu` to the one on `W1-Tue`
puts it right after a night shift.

`dotnet/roster/README.md` explains the words, the file formats and the cases.

## Stop

The program ends by itself when it has printed its result.
Ctrl+C stops it earlier.
