// SkillLimit.cs finds the shifts of a case that people without certain skills cannot work.

namespace LymCsharp.Roster;

/// <summary>
/// A shift that some people cannot work on some days, because every place on it needs a skill they have none of:
/// the same skill, or one of all the skills the shift needs, when nobody has two of them.
/// The closed days are among the days on which the shift needs anyone, and there is at least one of each.
/// The skills and the people kept out, who stand in the order of the case, are at least one each.
/// </summary>
public sealed record SkillLimit(
    Shift Shift, IReadOnlyList<string> Skills, int ClosedDays, int NeededDays, IReadOnlyList<Person> KeptOut)
{
    /// <summary>
    /// Returns every such limit of a case, one for each shift and set of skills, in the order of the shifts.
    /// </summary>
    public static IReadOnlyList<SkillLimit> FindAll(RosterCase rosterCase) =>
    [
        .. from shift in Shifts.All
           let needs = Enumerable.Range(0, rosterCase.Days)
               .Select(day => rosterCase.NeedOf(day, shift))
               .Where(need => need.People > 0)
               .ToList()
           from closed in needs.SelectMany(need => FindClosingSkills(rosterCase, need))
               .GroupBy(skills => string.Join('\n', skills))
           let skills = closed.First()
           let keptOut = rosterCase.People.Where(person => !skills.Any(person.Skills.Contains)).ToList()
           where keptOut.Count > 0
           select new SkillLimit(shift, skills, ClosedDays: closed.Count(), NeededDays: needs.Count, KeptOut: keptOut),
    ];

    /// <summary>
    /// Returns each set of skills that alone closes a shift with this need, which must be of at least one person:
    /// every skill that all places need, or else all the skills named, when they take up all places
    /// and nobody has two of them.
    /// </summary>
    private static IEnumerable<IReadOnlyList<string>> FindClosingSkills(RosterCase rosterCase, Need need)
    {
        var alone = need.Skills.Where(skill => skill.Value >= need.People).Select(skill => skill.Key).ToList();
        if (alone.Count > 0)
        {
            return alone.Select(skill => new[] { skill });
        }

        var together = need.Skills.Keys.Order(StringComparer.Ordinal).ToList();
        var takeAllPlaces = need.Skills.Values.Sum() >= need.People
                            && rosterCase.People.All(person => together.Count(person.Skills.Contains) <= 1);
        return takeAllPlaces ? [together] : [];
    }
}
