// StaffCount.cs counts who can work each day and names the needs that no roster can fill.

namespace LymCsharp.Roster;

/// <summary>
/// The count of who can work, which is everyone not on fixed absence.
/// </summary>
public static class StaffCount
{
    /// <summary>
    /// Returns one sentence, with both numbers, for each shift that needs more people, or more people with a skill,
    /// than can work that day, and for each other day whose shifts together do.
    /// The list is empty when the count rules out no roster.
    /// </summary>
    public static IReadOnlyList<string> FindShortages(RosterCase rosterCase)
    {
        var shortages = new List<string>();
        for (var day = 0; day < rosterCase.Days; day++)
        {
            var canWork = rosterCase.People.Where(person => !person.Absent.Contains(day)).ToList();
            var ofShifts = Shifts.All
                .SelectMany(shift => FindShiftShortages(rosterCase.NeedOf(day, shift), canWork, day, shift))
                .ToList();
            shortages.AddRange(ofShifts);
            var needed = Shifts.All.Sum(shift => rosterCase.NeedOf(day, shift).People);
            if (ofShifts.Count == 0 && needed > canWork.Count)
            {
                shortages.Add(
                    $"the shifts on {RosterDays.LongName(day)} need {needed} people together, and {canWork.Count} can work that day.");
            }
        }

        return shortages;
    }

    /// <summary>
    /// Returns one sentence for each number in a shift's need that is above the number of those who can work that day.
    /// </summary>
    private static IEnumerable<string> FindShiftShortages(Need need, List<Person> canWork, int day, Shift shift)
    {
        var place = $"the {shift.LongName()} on {RosterDays.LongName(day)}";
        if (need.People > canWork.Count)
        {
            yield return $"{place} needs {need.People} people, and {canWork.Count} can work that day.";
        }

        foreach (var (skill, least) in need.Skills)
        {
            var skilled = canWork.Count(person => person.Skills.Contains(skill));
            if (least > skilled)
            {
                yield return $"{place} needs {least} with the skill {skill}, and {skilled} of them can work that day.";
            }
        }
    }
}
