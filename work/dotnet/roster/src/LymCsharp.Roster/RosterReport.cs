// RosterReport.cs prints a roster, its broken hard rules, its points and its missed wishes for a person to read.

namespace LymCsharp.Roster;

/// <summary>
/// The text the program shows about a roster.
/// </summary>
public static class RosterReport
{
    private const int WeekWidth = 2 * RosterDays.PerWeek + 1;

    /// <summary>
    /// Prints one row per person and one column per day.
    /// Nobody in the roster works more than one shift a day.
    /// </summary>
    public static void WriteTable(TextWriter output, RosterCase rosterCase, DutyRoster roster)
    {
        var nameWidth = NameWidth(rosterCase);
        var weeks = Enumerable.Range(1, rosterCase.Weeks).ToList();
        WriteRow("", weeks.Select(week => $"Week {week}"));
        WriteRow("", weeks.Select(_ => "M T W T F S S"));
        foreach (var person in rosterCase.People)
        {
            var letters = Enumerable.Range(0, rosterCase.Days).Select(day => LetterOf(roster, person, day));
            WriteRow(person.Name, letters.Chunk(RosterDays.PerWeek).Select(week => string.Join(' ', week)));
        }

        output.WriteLine();
        output.WriteLine("D day 07-15, E evening 15-23, N night 23-07");
        output.WriteLine(". free, o free as asked for, h holiday, a fixed absence");

        // Prints a name and the cells of one row in columns.
        void WriteRow(string name, IEnumerable<string> cells) => output.WriteLine(
            (VisibleText.PadRight(name, nameWidth) + string.Concat(cells.Select(cell => cell.PadRight(WeekWidth)))).TrimEnd());
    }

    /// <summary>
    /// Prints each person's day shifts, evenings, nights, weekend shifts and shifts in all, each beside their share.
    /// </summary>
    public static void WriteShares(TextWriter output, RosterCase rosterCase, RosterScore score)
    {
        var nameWidth = NameWidth(rosterCase);
        string[] kinds = ["Day shifts", "Evenings", "Nights", "Weekend", "All shifts"];
        output.WriteLine("".PadRight(nameWidth) + string.Concat(kinds.Select(kind => $"{kind,13}")));
        output.WriteLine("".PadRight(nameWidth) + string.Concat(kinds.Select(_ => "   has  share")));
        foreach (var person in score.People)
        {
            FairShare[] shares =
                [person.DayShifts, person.Evenings, person.Nights, person.WeekendShifts, person.AllShifts];
            output.WriteLine(
                VisibleText.PadRight(person.Person.Name, nameWidth)
                + string.Concat(shares.Select(share => $"{share.Count,6}{share.ShareText,7}")));
        }
    }

    /// <summary>
    /// Prints which shifts a skill keeps people from, and whom, with an empty line before it.
    /// Prints nothing when there are no such shifts.
    /// </summary>
    public static void WriteSkillLimits(TextWriter output, RosterCase rosterCase)
    {
        var limits = SkillLimit.FindAll(rosterCase);
        if (limits.Count == 0)
        {
            return;
        }

        output.WriteLine();
        output.WriteLine("Shifts that a skill keeps people from:");
        foreach (var limit in limits)
        {
            output.WriteLine(
                $"  The {limit.Shift.LongName()} on {limit.ClosedDays} of {limit.NeededDays} days: "
                + $"every place needs the skill {JoinSkills(limit)}.");
            output.WriteLine(
                "    Cannot work it then: " + string.Join(", ", limit.KeptOut.Select(person => person.Name)));
        }
    }

    /// <summary>
    /// Prints each broken hard rule, or that all are kept.
    /// </summary>
    public static void WriteHardRules(TextWriter output, IReadOnlyList<string> broken)
    {
        output.WriteLine(broken.Count == 0 ? "Every hard rule is kept." : $"Broken hard rules: {broken.Count}");
        WriteIndented(output, broken);
    }

    /// <summary>
    /// Prints the points per kind of wish, the broken holiday days and every other missed wish.
    /// </summary>
    public static void WriteWishes(TextWriter output, RosterCase rosterCase, RosterScore score)
    {
        var nightLimits = SkillLimit.FindAll(rosterCase).Where(limit => limit.Shift == Shift.Night).ToList();
        output.WriteLine($"Points for missed wishes: {score.Points} (fewer is better, 0 is perfect)");
        WriteKind("Days off asked for", person => person.DayOffPoints);
        WriteKind("Nights shared fairly", person => person.NightPoints);
        WriteKind("Weekend shifts shared fairly", person => person.WeekendPoints);
        WriteKind("All shifts shared fairly", person => person.ShiftPoints);
        WriteKind("Single days", person => person.SingleDayPoints);

        var broken = score.People.Where(person => person.BrokenHoliday.Count > 0).ToList();
        output.WriteLine();
        output.WriteLine($"Broken holiday days: {score.BrokenHolidayDays}, people: {broken.Count}");
        WriteIndented(output, broken.Select(person => $"{person.Person.Name}: {JoinDays(person.BrokenHoliday)}"));

        output.WriteLine();
        output.WriteLine(score.Points == 0 ? "Other missed wishes: none" : "Other missed wishes:");
        WriteIndented(output, score.People.SelectMany(person => DescribeMissedWishes(person, nightLimits)));

        // Prints the points that one kind of wish costs all people together.
        void WriteKind(string kind, Func<PersonScore, long> points) =>
            output.WriteLine($"  {kind,-28}{score.People.Sum(points),6}");
    }

    /// <summary>
    /// Returns the width on the screen of a column that holds any name of the case with space after it.
    /// </summary>
    private static int NameWidth(RosterCase rosterCase) =>
        rosterCase.People.Max(person => VisibleText.WidthOf(person.Name)) + 2;

    /// <summary>
    /// Returns the letter a table shows for a person on a day:
    /// that of their first shift, or one that says why they are free.
    /// </summary>
    private static string LetterOf(DutyRoster roster, Person person, int day)
    {
        if (roster.Works(person, day))
        {
            return roster.ShiftsOf(person, day)[0].Letter();
        }

        return person.Absent.Contains(day) ? "a"
            : person.Holiday.Contains(day) ? "h"
            : person.DaysOff.Contains(day) ? "o"
            : ".";
    }

    /// <summary>
    /// Returns one line for each kind of wish that costs a person points.
    /// Too few nights stand with the skills that keep the person from some, which are among the given limits.
    /// </summary>
    private static IEnumerable<string> DescribeMissedWishes(PersonScore score, IReadOnlyList<SkillLimit> nightLimits)
    {
        var name = score.Person.Name;
        if (score.DayOffPoints > 0)
        {
            yield return $"{name}: works on {JoinDays(score.WorkedDaysOff)}, asked to be off ({score.DayOffPoints} points)";
        }

        if (score.NightPoints > 0)
        {
            var reasons = nightLimits
                .Where(limit => score.Nights.IsBelowShare && limit.KeptOut.Contains(score.Person))
                .Select(limit => $"; {limit.ClosedDays} of {limit.NeededDays} nights are only for the skill {JoinSkills(limit)}");
            yield return $"{name}: nights {score.Nights.Count}, share {score.Nights.ShareText} ({score.NightPoints} points)"
                         + string.Concat(reasons);
        }

        if (score.WeekendPoints > 0)
        {
            yield return $"{name}: weekend shifts {score.WeekendShifts.Count}, "
                         + $"share {score.WeekendShifts.ShareText} ({score.WeekendPoints} points)";
        }

        if (score.ShiftPoints > 0)
        {
            yield return $"{name}: all shifts {score.AllShifts.Count}, "
                         + $"share {score.AllShifts.ShareText} ({score.ShiftPoints} points)";
        }

        if (score.SingleDayPoints > 0)
        {
            yield return $"{name}: single days {JoinDays(score.SingleDays)} ({score.SingleDayPoints} points)";
        }
    }

    /// <summary>
    /// Returns the skills of a limit as one text, with "or" between them.
    /// </summary>
    private static string JoinSkills(SkillLimit limit) => string.Join(" or ", limit.Skills);

    /// <summary>
    /// Returns the names of days as one text, with commas between them.
    /// </summary>
    private static string JoinDays(IEnumerable<int> days) => string.Join(", ", days.Select(RosterDays.ShortName));

    /// <summary>
    /// Prints each line indented by two spaces.
    /// </summary>
    private static void WriteIndented(TextWriter output, IEnumerable<string> lines)
    {
        foreach (var line in lines)
        {
            output.WriteLine($"  {line}");
        }
    }
}
