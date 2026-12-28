// HardRules.cs holds the rules no roster may break, and finds where a roster breaks them.

namespace LymCsharp.Roster;

/// <summary>
/// The hard rules of a roster.
/// </summary>
public static class HardRules
{
    /// <summary>
    /// The most days in a row a person may work.
    /// </summary>
    public const int MostDaysInARow = 5;

    /// <summary>
    /// Returns one sentence for each place where a roster breaks a hard rule, naming the rule and where it is broken.
    /// The list is empty when the roster keeps every hard rule.
    /// </summary>
    public static IReadOnlyList<string> FindBroken(RosterCase rosterCase, DutyRoster roster) =>
    [
        .. FindWrongStaffing(rosterCase, roster),
        .. rosterCase.People.SelectMany(person => FindBrokenDays(rosterCase, roster, person)),
        .. rosterCase.People.SelectMany(person => FindLongRuns(rosterCase, roster, person)),
        .. rosterCase.People.SelectMany(person => FindFullWeeks(rosterCase, roster, person)),
    ];

    /// <summary>
    /// Reports whether a person can take a shift without breaking a rule about that person.
    /// The person must have no shift on any later day.
    /// </summary>
    public static bool AllowNext(DutyRoster roster, Person person, int day, Shift shift)
    {
        var daysBefore = Enumerable.Range(1, Math.Min(day, MostDaysInARow)).Select(back => day - back).ToList();
        var shiftsThisWeek = Enumerable.Range(day - day % RosterDays.PerWeek, day % RosterDays.PerWeek)
            .Sum(earlier => roster.ShiftsOf(person, earlier).Count);
        return !person.Absent.Contains(day)
               && !roster.Works(person, day)
               && shiftsThisWeek < person.ShiftsPerWeek
               && (day == 0 || roster.ShiftsOf(person, day - 1).All(before => before.LeavesRestBefore(shift)))
               && (daysBefore.Count < MostDaysInARow || daysBefore.Any(before => !roster.Works(person, before)));
    }

    /// <summary>
    /// Returns one sentence for each shift with the wrong number of people,
    /// and one for each skill that too few people on a shift have.
    /// </summary>
    private static IEnumerable<string> FindWrongStaffing(RosterCase rosterCase, DutyRoster roster)
    {
        for (var day = 0; day < rosterCase.Days; day++)
        {
            foreach (var shift in Shifts.All)
            {
                var need = rosterCase.NeedOf(day, shift);
                var people = roster.PeopleOn(day, shift);
                var place = $"the {shift.LongName()} on {RosterDays.LongName(day)}";
                if (people.Count != need.People)
                {
                    yield return $"Number of people: {place} has {people.Count} and needs exactly {need.People}.";
                }

                foreach (var (skill, least) in need.Skills)
                {
                    var skilled = people.Count(person => person.Skills.Contains(skill));
                    if (skilled < least)
                    {
                        yield return $"Skill: {place} has {skilled} with the skill {skill} and needs at least {least}.";
                    }
                }
            }
        }
    }

    /// <summary>
    /// Returns one sentence for each time a person works more than one shift a day, works on a day of fixed absence,
    /// or has too little rest since the day before.
    /// </summary>
    private static IEnumerable<string> FindBrokenDays(RosterCase rosterCase, DutyRoster roster, Person person)
    {
        for (var day = 0; day < rosterCase.Days; day++)
        {
            var shifts = roster.ShiftsOf(person, day);
            if (shifts.Count == 0)
            {
                continue;
            }

            if (shifts.Count > 1)
            {
                yield return $"One shift a day: {person.Name} works {shifts.Count} shifts on {RosterDays.LongName(day)}.";
            }

            if (person.Absent.Contains(day))
            {
                yield return $"Fixed absence: {person.Name} works on {RosterDays.LongName(day)}, a day of fixed absence.";
            }

            var before = day > 0 ? roster.ShiftsOf(person, day - 1) : [];
            if (before.Count > 0 && !before[^1].LeavesRestBefore(shifts[0]))
            {
                yield return $"11 hours off: {person.Name} has too little rest between "
                             + $"the {before[^1].LongName()} on {RosterDays.LongName(day - 1)} and "
                             + $"the {shifts[0].LongName()} on {RosterDays.LongName(day)}.";
            }
        }
    }

    /// <summary>
    /// Returns one sentence for each run of working days of a person that is longer than allowed.
    /// </summary>
    private static IEnumerable<string> FindLongRuns(RosterCase rosterCase, DutyRoster roster, Person person)
    {
        var run = 0;
        for (var day = 0; day <= rosterCase.Days; day++)
        {
            if (day < rosterCase.Days && roster.Works(person, day))
            {
                run++;
                continue;
            }

            if (run > MostDaysInARow)
            {
                yield return $"{MostDaysInARow} days in a row: {person.Name} works {run} days in a row, "
                             + $"from {RosterDays.LongName(day - run)} to {RosterDays.LongName(day - 1)}.";
            }

            run = 0;
        }
    }

    /// <summary>
    /// Returns one sentence for each week in which a person works more shifts than their contract gives.
    /// </summary>
    private static IEnumerable<string> FindFullWeeks(RosterCase rosterCase, DutyRoster roster, Person person)
    {
        for (var week = 0; week < rosterCase.Weeks; week++)
        {
            var shifts = Enumerable.Range(week * RosterDays.PerWeek, RosterDays.PerWeek)
                .Sum(day => roster.ShiftsOf(person, day).Count);
            if (shifts > person.ShiftsPerWeek)
            {
                yield return $"Contract: {person.Name} works {shifts} shifts in week {week + 1}, "
                             + $"and the contract gives {person.ShiftsPerWeek}.";
            }
        }
    }
}
