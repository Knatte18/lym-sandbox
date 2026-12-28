// SimpleMethod.cs makes a roster the way a sensible person does with pen and paper.

namespace LymCsharp.Roster;

/// <summary>
/// The place at which a roster could not be continued: a shift, how many people it had by then,
/// and the skill the place needs, or null when anyone would do.
/// </summary>
public sealed record EmptyPlace(int Day, Shift Shift, int PeopleSoFar, string? Skill);

/// <summary>
/// The simple method: it fills one place at a time, in the order of the days, and never goes back.
/// </summary>
public static class SimpleMethod
{
    private static readonly Load NoLoad = new(0, 1);

    /// <summary>
    /// Makes a roster for a case that keeps every hard rule.
    /// When no person is allowed on a place, or a shift is full before its skills are covered,
    /// it returns that place, and the roster holds only the people placed before it.
    /// </summary>
    public static (DutyRoster Roster, EmptyPlace? StoppedAt) Fill(RosterCase rosterCase)
    {
        var roster = new DutyRoster(rosterCase.Days);
        var weights = new Weights(rosterCase);
        for (var day = 0; day < rosterCase.Days; day++)
        {
            foreach (var shift in Shifts.All)
            {
                var stoppedAt = FillShift(rosterCase, roster, weights, day, shift);
                if (stoppedAt is not null)
                {
                    return (roster, stoppedAt);
                }
            }
        }

        return (roster, null);
    }

    /// <summary>
    /// Puts on a shift the people it needs and returns null, or returns the place at which it could not go on.
    /// The shift must have nobody on it, and nobody may have a shift on a later day.
    /// </summary>
    private static EmptyPlace? FillShift(RosterCase rosterCase, DutyRoster roster, Weights weights, int day, Shift shift)
    {
        var need = rosterCase.NeedOf(day, shift);
        var placed = roster.PeopleOn(day, shift);
        foreach (var (skill, least) in need.Skills)
        {
            while (placed.Count(person => person.Skills.Contains(skill)) < least)
            {
                if (placed.Count == need.People || !TryFillPlace(rosterCase, roster, weights, day, shift, skill))
                {
                    return new EmptyPlace(day, shift, placed.Count, skill);
                }
            }
        }

        while (placed.Count < need.People)
        {
            if (!TryFillPlace(rosterCase, roster, weights, day, shift, skill: null))
            {
                return new EmptyPlace(day, shift, placed.Count, Skill: null);
            }
        }

        return null;
    }

    /// <summary>
    /// Puts on a shift one person who is allowed to take it, with the skill unless it is null,
    /// and reports whether there was one.
    /// Nobody may have a shift on a later day.
    /// </summary>
    private static bool TryFillPlace(
        RosterCase rosterCase, DutyRoster roster, Weights weights, int day, Shift shift, string? skill)
    {
        var chosen = rosterCase.People
            .Where(person => skill is null || person.Skills.Contains(skill))
            .Where(person => HardRules.AllowNext(roster, person, day, shift))
            .OrderBy(person => person.Holiday.Contains(day))
            .ThenBy(person => person.DaysOff.Contains(day))
            .ThenBy(person => shift == Shift.Night ? LoadOf(person, IsNight) : NoLoad)
            .ThenBy(person => RosterDays.IsWeekend(day) ? LoadOf(person, IsWeekendShift) : NoLoad)
            .ThenBy(person => LoadOf(person, (_, _) => true))
            .FirstOrDefault();
        if (chosen is null)
        {
            return false;
        }

        roster.Assign(chosen, day, shift);
        return true;

        // Returns how many of a person's shifts up to this day count, beside the person's weight.
        Load LoadOf(Person person, Func<int, Shift, bool> counts) => new(
            Enumerable.Range(0, day + 1).Sum(earlier => roster.ShiftsOf(person, earlier).Count(s => counts(earlier, s))),
            weights.Of(person));
    }

    /// <summary>
    /// Reports whether a shift is a night shift, on whichever day.
    /// </summary>
    private static bool IsNight(int day, Shift shift) => shift == Shift.Night;

    /// <summary>
    /// Reports whether a shift starts on a Saturday or a Sunday.
    /// </summary>
    private static bool IsWeekendShift(int day, Shift shift) => RosterDays.IsWeekend(day);

    /// <summary>
    /// A number of shifts divided by a person's weight, compared exactly.
    /// Every load of weight 0 is equal to the others of weight 0 and heavier than any other load.
    /// </summary>
    private readonly record struct Load(long Count, long Weight) : IComparable<Load>
    {
        public int CompareTo(Load other) => (Weight, other.Weight) switch
        {
            (0, 0) => 0,
            (0, _) => 1,
            (_, 0) => -1,
            _ => (Count * other.Weight).CompareTo(other.Count * Weight),
        };
    }
}
