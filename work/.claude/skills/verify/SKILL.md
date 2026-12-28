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

Plan a roster, make one with the simple method, check the file it saved, and compare the two methods:

```sh
dotnet run --no-build -c Release --project dotnet/roster/src/LymCsharp.Roster -- plan dotnet/roster/cases/calm.json dotnet/roster/out/calm.json
dotnet run --no-build -c Release --project dotnet/roster/src/LymCsharp.Roster -- simple dotnet/roster/cases/mini.json dotnet/roster/out/mini.json
dotnet run --no-build -c Release --project dotnet/roster/src/LymCsharp.Roster -- check dotnet/roster/cases/mini.json dotnet/roster/out/mini.json
dotnet run --no-build -c Release --project dotnet/roster/src/LymCsharp.Roster -- compare dotnet/roster/cases
```

Save rosters only under `dotnet/roster/out/`, which git ignores, never under `dotnet/roster/cases/`.

## Read the result

- `plan` and `simple` print the table, each person's day shifts, evenings, nights, weekend shifts and shifts in all
  beside their shares, the shifts a skill keeps people from when there are any, the points per kind of wish,
  the broken holiday days and the missed wishes, and then the path they saved to.
  Read the table of a planned roster as well as its points: does it look fair to the people in it?
- `plan` on `calm` names Clara and Grete as unable to work the day shift, which needs the skill `lead` every day.
  They have no day shifts and more evenings than the others, and the leads share the other evenings evenly.
- `plan` on `short-staffed` breaks 4 holiday days of 4 people,
  and on `impossible` it names the night shift on Wednesday of week 2 and saves nothing.
- `compare` prints one line per comparison case and their sum, and then whether the planned points are within the limits.
  When a case was not compared by both methods, it says that the limits are not judged instead.
  A line that says `NO` does not change the exit code.
- `check` prints the broken hard rules, or that every one is kept, and then the points and the missed wishes.
- `echo $?` right after a command shows its exit code:
  0 for a roster that keeps every hard rule, 1 for no roster or a broken hard rule, 2 for input that cannot be read.
  `compare` also exits 1 when a listed case has no file or the simple method's points differ from `reference.json`.
- Problems that stop a command go to standard error.

For `mini`, `simple` gives 18 points, all for single days.
To see a broken rule named, change a saved roster by hand and run `check` on it:
in `dotnet/roster/out/mini.json`, moving Bo from the day shift on `W1-Thu` to the one on `W1-Tue`
puts it right after a night shift.

`dotnet/roster/README.md` explains the words, the file formats and the cases.

## Stop

The program ends by itself when it has printed its result.
Ctrl+C stops it earlier.
