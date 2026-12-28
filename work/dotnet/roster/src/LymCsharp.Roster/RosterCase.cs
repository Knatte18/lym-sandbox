// RosterCase.cs defines a case: the people, what each shift needs, and what people wish for.

namespace LymCsharp.Roster;

/// <summary>
/// A person who can be put on shifts.
/// No day is in more than one of the three sets of days.
/// </summary>
public sealed class Person
{
    public required string Name { get; init; }

    /// <summary>
    /// The most shifts the person works from a Monday to the Sunday after it, from 1 to 7.
    /// </summary>
    public required int ShiftsPerWeek { get; init; }

    public required IReadOnlySet<string> Skills { get; init; }

    /// <summary>
    /// The single days the person asks to have off.
    /// </summary>
    public required IReadOnlySet<int> DaysOff { get; init; }

    /// <summary>
    /// The days the person wishes to be on holiday.
    /// </summary>
    public required IReadOnlySet<int> Holiday { get; init; }

    /// <summary>
    /// The days the person cannot work, such as sickness.
    /// </summary>
    public required IReadOnlySet<int> Absent { get; init; }
}

/// <summary>
/// What one shift on one day needs: exactly a number of people, and among them at least a number with each skill named.
/// </summary>
public sealed record Need(int People, IReadOnlyDictionary<string, int> Skills);

/// <summary>
/// The input a roster is made from: whole weeks from a Monday, the people in file order, and the need of every shift.
/// </summary>
public sealed class RosterCase(string name, int weeks, IReadOnlyList<Person> people, Need[,] needs)
{
    public string Name { get; } = name;

    public int Weeks { get; } = weeks;

    public int Days { get; } = weeks * RosterDays.PerWeek;

    public IReadOnlyList<Person> People { get; } = people;

    /// <summary>
    /// Returns what a shift on a day needs.
    /// </summary>
    public Need NeedOf(int day, Shift shift) => needs[day, (int)shift];
}
