// DutyRoster.cs defines a roster: which people work each shift.

namespace LymCsharp.Roster;

/// <summary>
/// The people on each shift of a number of days.
/// It can hold any assignment, also one that breaks a hard rule, but nobody is on the same shift twice.
/// A new roster has nobody on any shift.
/// </summary>
public sealed class DutyRoster(int days)
{
    private readonly List<Person>[] _peopleByShift =
        [.. Enumerable.Range(0, days * Shifts.All.Count).Select(_ => new List<Person>())];

    /// <summary>
    /// Returns the people on a shift, in the order they were put there.
    /// </summary>
    public IReadOnlyList<Person> PeopleOn(int day, Shift shift) => ListOf(day, shift);

    /// <summary>
    /// Puts a person on a shift they are not on yet.
    /// </summary>
    public void Assign(Person person, int day, Shift shift) => ListOf(day, shift).Add(person);

    /// <summary>
    /// Returns the shifts a person starts on a day, the earliest first.
    /// </summary>
    public IReadOnlyList<Shift> ShiftsOf(Person person, int day) =>
        [.. Shifts.All.Where(shift => ListOf(day, shift).Contains(person))];

    /// <summary>
    /// Reports whether a person starts any shift on a day.
    /// </summary>
    public bool Works(Person person, int day) => ShiftsOf(person, day).Count > 0;

    /// <summary>
    /// Returns the list that holds the people on a shift; a change to it changes the roster.
    /// </summary>
    private List<Person> ListOf(int day, Shift shift) => _peopleByShift[day * Shifts.All.Count + (int)shift];
}
