// Comparison.cs runs the simple method and the search over the comparison cases and prints how they compare.

using System.Diagnostics;
using System.Globalization;

namespace LymCsharp.Roster;

/// <summary>
/// The comparison of planned rosters with those of the simple method.
/// </summary>
public static class Comparison
{
    private static readonly int[] PercentLimits = [50, 5];

    /// <summary>
    /// Compares both methods on every case that the reference file of a directory lists,
    /// prints one line per case, their sum and, when every case was compared, the limits on the points,
    /// and reports whether every case was there, gave rosters that keep every hard rule
    /// and gave the simple method the points of the reference file.
    /// Whatever stands in the way of that goes to the error writer.
    /// </summary>
    public static bool Run(string directory, TextWriter output, TextWriter error)
    {
        var reference = ReferenceFile.Read(Path.Combine(directory, ReferenceFile.Name));
        var nameWidth = reference.Max(entry => VisibleText.WidthOf(entry.Key)) + 2;
        var results = new List<CaseResult>();
        var hasProblems = false;
        output.WriteLine($"{"".PadRight(nameWidth)}   Simple  Planned  Percent  Broken holiday  Seconds");
        foreach (var (name, expectedPoints) in reference)
        {
            var casePath = Path.Combine(directory, $"{name}.json");
            if (!File.Exists(casePath))
            {
                Report($"{name}: {ReferenceFile.Name} lists this case, and there is no file {casePath}.");
                continue;
            }

            var result = CompareCase(CaseFile.Read(casePath), name);
            foreach (var problem in FindProblems(result, expectedPoints))
            {
                Report(problem);
            }

            results.Add(result);
            output.WriteLine(Row(name, result.Simple?.Points, result.Planned?.Points, [result], result.PlannedRules));
        }

        var kept = results.Count(result => result.Planned is not null && result.PlannedBroken.Count == 0);
        var compared = results.Where(result => result.IsComplete).ToList();
        output.WriteLine(Row(
            "Sum",
            compared.Count > 0 ? compared.Sum(result => result.Simple!.Points) : null,
            compared.Count > 0 ? compared.Sum(result => result.Planned!.Points) : null,
            results,
            $"{kept} of {reference.Count} planned rosters keep every hard rule"));
        output.WriteLine();
        WriteLimits(output, compared, reference.Count);
        return !hasProblems;

        // Writes one problem at once, so that a later case that cannot be read does not hide it.
        void Report(string problem)
        {
            error.WriteLine(problem);
            hasProblems = true;
        }

        // Returns one line of the table: the points of each method, null where there are none,
        // then the broken holiday days and the seconds of the cases, and a remark.
        string Row(string title, long? simple, long? planned, IReadOnlyCollection<CaseResult> cases, string remark)
        {
            var percent = simple > 0 && planned is not null
                ? (100.0 * planned.Value / simple.Value).ToString("0.0", CultureInfo.InvariantCulture)
                : "-";
            var seconds = cases.Sum(result => result.PlanningTime.TotalSeconds).ToString("0.00", CultureInfo.InvariantCulture);
            var points = $"{simple?.ToString(CultureInfo.InvariantCulture) ?? "-",9}"
                         + $"{planned?.ToString(CultureInfo.InvariantCulture) ?? "-",9}{percent,9}";
            var brokenHoliday = cases.Sum(result => result.Planned?.BrokenHolidayDays ?? 0);
            return $"{VisibleText.PadRight(title, nameWidth)}{points}{brokenHoliday,16}{seconds,9}  {remark}";
        }
    }

    /// <summary>
    /// Makes a roster with each method for a case, under the name the reference file gives it.
    /// </summary>
    private static CaseResult CompareCase(RosterCase rosterCase, string name)
    {
        var (simple, stoppedAt) = SimpleMethod.Fill(rosterCase);
        var watch = Stopwatch.StartNew();
        var planned = StaffCount.FindShortages(rosterCase).Count == 0 ? RosterSearch.Find(rosterCase).Roster : null;
        watch.Stop();
        return new CaseResult(
            name,
            stoppedAt is null ? new RosterScore(rosterCase, simple) : null,
            planned is null ? null : new RosterScore(rosterCase, planned),
            planned is null ? [] : HardRules.FindBroken(rosterCase, planned),
            watch.Elapsed);
    }

    /// <summary>
    /// Returns one sentence for each way in which a case's result is not as it must be,
    /// given the points the simple method must get.
    /// </summary>
    private static IEnumerable<string> FindProblems(CaseResult result, long expectedPoints)
    {
        if (result.Simple is null)
        {
            yield return $"{result.Name}: the simple method found no roster, and {ReferenceFile.Name} says {expectedPoints} points.";
        }
        else if (result.Simple.Points != expectedPoints)
        {
            yield return $"{result.Name}: the simple method gives {result.Simple.Points} points, "
                         + $"and {ReferenceFile.Name} says {expectedPoints}.";
        }

        if (result.Planned is null)
        {
            yield return $"{result.Name}: no roster was found; plan the case to see why.";
        }

        foreach (var broken in result.PlannedBroken)
        {
            yield return $"{result.Name}: {broken}";
        }
    }

    /// <summary>
    /// Prints, for each limit on the planned points, whether they are within it,
    /// and which cases have more points planned than with the simple method.
    /// The results are those of the cases for which both methods made a roster;
    /// when they are fewer than the listed cases, prints only that the limits are not judged.
    /// </summary>
    private static void WriteLimits(TextWriter output, List<CaseResult> compared, int listed)
    {
        if (compared.Count < listed)
        {
            output.WriteLine($"Only {compared.Count} of {listed} cases were compared, so the limits are not judged.");
            return;
        }

        var simple = compared.Sum(result => result.Simple!.Points);
        var planned = compared.Sum(result => result.Planned!.Points);
        foreach (var limit in PercentLimits)
        {
            var verdict = 100 * planned <= limit * simple ? "yes" : "NO";
            output.WriteLine($"Planned points at most {limit} % of the simple method's in sum: {verdict}");
        }

        var worse = compared.Where(result => result.Planned!.Points > result.Simple!.Points).Select(result => result.Name).ToList();
        output.WriteLine($"No case with more points planned: {(worse.Count == 0 ? "yes" : $"NO, {string.Join(", ", worse)}")}");
    }

    /// <summary>
    /// What both methods made of one case.
    /// A score is null when the method found no roster, and the broken hard rules are those of the planned roster.
    /// </summary>
    private sealed record CaseResult(
        string Name, RosterScore? Simple, RosterScore? Planned, IReadOnlyList<string> PlannedBroken, TimeSpan PlanningTime)
    {
        public bool IsComplete => Simple is not null && Planned is not null;

        /// <summary>
        /// Whether the planned roster keeps the hard rules, in words.
        /// </summary>
        public string PlannedRules => Planned is null ? "no planned roster"
            : PlannedBroken.Count == 0 ? "the planned roster keeps every hard rule"
            : $"the planned roster breaks hard rules: {PlannedBroken.Count}";
    }
}
