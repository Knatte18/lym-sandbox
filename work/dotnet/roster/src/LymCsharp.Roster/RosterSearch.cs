// RosterSearch.cs searches for a roster that keeps every hard rule and misses as few wishes as possible.

namespace LymCsharp.Roster;

/// <summary>
/// The search for a good roster.
/// It does an amount of work that depends on the case alone, so the same case always gives the same roster.
/// </summary>
public static class RosterSearch
{
    private const int ShortRuns = 4;
    private const int SwapsPerStageAndPerson = 1000;
    private const int SwapsPerStageAndPersonInExtraRun = 4000;

    // The time of a swap grows with the number of skills a case needs, so the extra run gets fewer swaps the more there are.
    private const int MostSwapsPerStageInExtraRun = 196_000;

    /// <summary>
    /// Returns the best roster the search finds that keeps every hard rule,
    /// or null and the shift that was hardest to fill.
    /// Rosters are ranked by the fewest broken holiday days, then by the smallest sum of each person's squared,
    /// then by the fewest points, and last by day shifts, evenings and nights close to each person's shares, even weeks
    /// and few changes of shift from one working day to the next, weighed together.
    /// The search goes on for longer when the best roster would otherwise break a holiday day.
    /// On every day, the case must need no more people than it has.
    /// </summary>
    public static (DutyRoster? Roster, (int Day, Shift Shift) HardestToFill) Find(RosterCase rosterCase)
    {
        Draft? best = null;
        var missing = new int[rosterCase.Days, Shifts.All.Count];
        for (var run = 0; run < ShortRuns; run++)
        {
            Search(seed: run, swapsPerStage: SwapsPerStageAndPerson * rosterCase.People.Count);
        }

        if (best?.BestCost.HolidayDays > 0)
        {
            var most = MostSwapsPerStageInExtraRun / (1 + Draft.SkillsNeeded(rosterCase).Count());
            Search(seed: ShortRuns, swapsPerStage: Math.Min(SwapsPerStageAndPersonInExtraRun * rosterCase.People.Count, most));
        }

        var hardest = Enumerable.Range(0, rosterCase.Days)
            .SelectMany(day => Shifts.All.Select(shift => (Day: day, Shift: shift)))
            .MaxBy(place => missing[place.Day, (int)place.Shift]);
        return (best?.ToRoster(), hardest);

        // Improves a new draft with random numbers of its own, and keeps it when it is the best so far.
        void Search(int seed, int swapsPerStage)
        {
            var draft = new Draft(rosterCase, new RandomNumbers((ulong)seed));
            draft.Improve(swapsPerStage);
            draft.AddMissingPeople(missing);
            if (draft.HasRoster && (best is null || draft.BestCost.CompareTo(best.BestCost) < 0))
            {
                best = draft;
            }
        }
    }
}
