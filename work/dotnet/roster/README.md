# Roster

A program for the terminal that writes who works when at a place that is staffed around the clock,
such as a hospital ward.
It reads a file of people, shifts and wishes, makes a roster and shows how good the roster is.
It needs the .NET 10 SDK.

Run every command below in the folder that holds `dotnet/`.

## Make a roster

```sh
dotnet run -c Release --project dotnet/roster/src/LymCsharp.Roster -- simple dotnet/roster/cases/calm.json dotnet/roster/out/calm.json
```

The first file is the case: the people, what each shift needs, and what people wish for.
The second is where the program saves the roster.
It creates the folder when it is missing, and replaces a file that is already there,
but it refuses the path of the case file.
It does not notice that a link, or a path in other upper and lower case, leads to that file.
Git ignores `dotnet/roster/out/`.

The program prints a table with one row per person and one column per day:

| Letter | Meaning |
| --- | --- |
| `D` | Day shift, 07 to 15 |
| `E` | Evening shift, 15 to 23 |
| `N` | Night shift, 23 to 07 the next morning; it belongs to the day it starts on |
| `.` | Free |
| `o` | Free, as the person asked for |
| `h` | On holiday |
| `a` | Fixed absence, such as sickness |

Below the table stand each person's nights, weekend shifts and shifts in all, each beside their share,
then the points, the broken holiday days and each missed wish.
Days are written as week and weekday, such as `W2-Wed` for Wednesday of week 2.

## Check a roster

```sh
dotnet run -c Release --project dotnet/roster/src/LymCsharp.Roster -- check dotnet/roster/cases/calm.json dotnet/roster/out/calm.json
```

This reads a saved roster and its case, names each broken hard rule, and prints the points and the missed wishes.
You can change the saved file by hand and check it again.

## Exit codes

| Code | Meaning |
| --- | --- |
| 0 | The roster keeps every hard rule |
| 1 | No roster was found, or the roster breaks a hard rule |
| 2 | The command line, a case or a roster cannot be read, or the roster cannot be saved |

## What the words mean

A **hard rule** is one a roster must never break, whatever people wish for:

- Each shift has exactly the number of people it needs.
- Nobody works more than one shift a day.
- Everyone has at least 11 hours off between two shifts.
  A day or evening shift can therefore not follow a night shift the day before, nor a day shift an evening shift.
- Nobody works more than 5 days in a row.
- Nobody works more shifts from Monday to Sunday than their contract gives.
- Nobody works on a day of fixed absence.
- A shift that needs people with a skill, such as leading the shift, has at least that many of them.

A **wish** is something the roster should meet when it can, such as a holiday, a day off, or an equal part of the nights.
Some wishes get in each other's way, so a good roster may still miss a few.

**Points** measure how much a roster misses.
Each missed wish costs points, so fewer are better, and 0 is perfect:

| Wish | Points |
| --- | --- |
| A day off someone asked for | 10 for the first one a person has to work, 20 for the second, 30 for the third, and so on |
| Nights shared fairly | 5 for each whole night a person is above or below their share |
| Weekend shifts shared fairly | 4 for each whole shift above or below the share |
| All shifts shared fairly | 4 for each whole shift above or below the share |
| No single days | 2 for a single day off between two working days, or a single working day between two days off |

Broken holiday days weigh more than any points, so the program counts them apart and names each person and day.

A person's **share** is how much of the work would be fair for them.
Someone with 5 shifts a week should have more nights than someone with 3,
and someone who is away for a week should have fewer than someone who is there all the time.
So the program gives each person a weight:
their shifts per week, times the part of the roster's days on which they are neither on holiday nor absent.
Their share of the nights is all nights, times their weight, divided by everyone's weights together.
Weekend shifts, which start on a Saturday or a Sunday, and shifts in all are shared the same way.
A share is seldom a whole number, so only whole shifts away from it cost points: 5 nights cost nothing when the share is 4.20.

## The simple method

`simple` works as a careful person does with pen and paper.
It takes the days in order, and the day, evening and night shift within each day,
and fills one place at a time, those that need a skill first.
Each place goes to someone the hard rules allow, chosen by the first of these that decides:

1. someone who does not wish for holiday that day;
2. someone who did not ask for that day off;
3. on a night shift, whoever has the fewest nights for their weight;
4. on a Saturday or Sunday, whoever has the fewest weekend shifts for their weight;
5. whoever has the fewest shifts for their weight;
6. whoever stands first in the file.

It never changes a place it has filled.
When nobody is allowed to take one, or a shift is full before its skills are covered,
it stops, names the shift and saves nothing.

## Case files

A case is a JSON file that covers one to four whole weeks from a Monday:

```json
{
  "name": "example",
  "weeks": 2,
  "needs": [
    { "days": ["all"], "shift": "D", "people": 2, "skills": { "lead": 1 } },
    { "days": ["weekdays"], "shift": "E", "people": 1 },
    { "days": ["W2-Wed"], "shift": "D", "people": 3, "skills": { "lead": 1 } }
  ],
  "people": [
    { "name": "Kim", "contract": 5, "skills": ["lead"], "daysOff": ["W1-Fri"], "holiday": ["W2"] },
    { "name": "Robin", "contract": 3, "absent": ["W1-Tue to W1-Thu"] }
  ]
}
```

The example only shows the format: two people are too few for these shifts, so `simple` stops on it.

- A line in `needs` says how many people a shift needs on some days, and how many of them need a skill.
  A later line replaces an earlier one for its days and shift, and a shift that no line names needs nobody.
- `contract` is the most shifts the person works in a week.
- `skills`, `daysOff`, `holiday` and `absent` may be left out.
  A day may stand in only one of the last three.

A list of days may hold any of these:

| Text | Days |
| --- | --- |
| `all`, `weekdays`, `weekends` | Those days in every week |
| `Wed` | Wednesday in every week |
| `W2` | The whole of week 2 |
| `W2-Wed` | One day |
| `W2-Wed to W2-Fri` | From the first day to the last |

## Roster files

A roster is a JSON file with one line per day, which lists the people on each shift.
Every day of the case is there, in order:

```json
{
  "days": [
    {"day":"W1-Mon","D":["Kim","Robin"],"E":[],"N":[]}
  ]
}
```

It names no more than the people, so it can also hold a roster that breaks a hard rule.

## The cases

| Case | What it is |
| --- | --- |
| `mini` | One week and four people, small enough to work out by hand |
| `calm`, `part-time`, `medium`, `busy`, `large`, `tight` | Four weeks each, from few people and little work to many people and little slack |
| `short-staffed` | Two days on which somebody has to work on a wished holiday |
| `impossible` | A day with too few people for any roster |

`cases/reference.json` holds the points the simple method gets
on `calm`, `part-time`, `medium`, `busy`, `large` and `tight`.
They are a fixed measure to hold other rosters against,
so neither those cases, nor the hard rules, nor the rules for points, nor the simple method
may change in a way that alters them.
