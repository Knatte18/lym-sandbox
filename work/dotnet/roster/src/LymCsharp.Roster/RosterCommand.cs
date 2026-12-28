// RosterCommand.cs reads the command line and runs the command it names.

namespace LymCsharp.Roster;

/// <summary>
/// The program's command line.
/// </summary>
public static class RosterCommand
{
    /// <summary>
    /// The exit code for a roster that keeps every hard rule, and for a comparison in which all of them do.
    /// </summary>
    public const int Kept = 0;

    /// <summary>
    /// The exit code when no roster was found, when a roster breaks a hard rule,
    /// or when a comparison lacks a case or gives other points than its reference file.
    /// </summary>
    public const int NotKept = 1;

    /// <summary>
    /// The exit code for arguments or files that cannot be used.
    /// </summary>
    public const int BadInput = 2;

    private const string Usage =
        """
        usage:
          plan <case file> <roster file>     search for a good roster, and save it to the roster file
          simple <case file> <roster file>   make a roster with the simple method, and save it to the roster file
          check <case file> <roster file>    check a saved roster against its case
          compare <directory of cases>       compare plan with simple on the cases that reference.json lists
        """;

    /// <summary>
    /// Runs the command the arguments name, prints its result to one writer and problems to the other,
    /// and returns the exit code.
    /// </summary>
    public static int Run(string[] args, TextWriter output, TextWriter error)
    {
        try
        {
            switch (args)
            {
                case ["plan" or "simple" or "check", "", _]:
                    return RefuseEmptyPath("case file", error);
                case ["plan" or "simple" or "check", _, ""]:
                    return RefuseEmptyPath("roster file", error);
                case ["compare", ""]:
                    return RefuseEmptyPath("directory of cases", error);
                case ["plan", var casePath, var rosterPath]:
                    return Plan(casePath, rosterPath, output, error);
                case ["simple", var casePath, var rosterPath]:
                    return Simple(casePath, rosterPath, output, error);
                case ["check", var casePath, var rosterPath]:
                    return Check(casePath, rosterPath, output);
                case ["compare", var directory]:
                    return Comparison.Run(directory, output, error) ? Kept : NotKept;
                default:
                    error.WriteLine(Usage);
                    return BadInput;
            }
        }
        catch (RosterFileException problem)
        {
            error.WriteLine(problem.Message);
            return BadInput;
        }
    }

    /// <summary>
    /// Prints that the path of something the command needs is empty, and returns the exit code.
    /// </summary>
    private static int RefuseEmptyPath(string what, TextWriter error)
    {
        error.WriteLine($"The path of the {what} is empty. A shell variable that is not set gives an empty path.");
        return BadInput;
    }

    /// <summary>
    /// Searches for a good roster for the case in one file, saves it to the roster file, prints it
    /// and returns the exit code.
    /// When no roster is found, it prints why to the error writer and saves nothing.
    /// </summary>
    private static int Plan(string casePath, string rosterPath, TextWriter output, TextWriter error)
    {
        var rosterCase = ReadCaseToFill(casePath, rosterPath);
        var shortages = StaffCount.FindShortages(rosterCase);
        if (shortages.Count > 0)
        {
            foreach (var shortage in shortages)
            {
                error.WriteLine($"No roster is possible: {shortage}");
            }

            return NotKept;
        }

        var (roster, hardest) = RosterSearch.Find(rosterCase);
        if (roster is null)
        {
            error.WriteLine(
                "No roster was found, though one may exist. "
                + $"The hardest to fill was the {hardest.Shift.LongName()} on {RosterDays.LongName(hardest.Day)}.");
            return NotKept;
        }

        SaveAndPrint(rosterPath, rosterCase, roster, madeBy: "the planner", output);
        var brokenHoliday = new RosterScore(rosterCase, roster).BrokenHolidayDays;
        if (brokenHoliday > 0)
        {
            output.WriteLine();
            output.WriteLine(
                $"Broken holiday days: {brokenHoliday} is the fewest the search found. A roster with fewer may still exist.");
        }

        return Kept;
    }

    /// <summary>
    /// Makes a roster for the case in one file with the simple method, saves it to the roster file, prints it
    /// and returns the exit code.
    /// When no roster is found, it prints why to the error writer and saves nothing.
    /// </summary>
    private static int Simple(string casePath, string rosterPath, TextWriter output, TextWriter error)
    {
        var rosterCase = ReadCaseToFill(casePath, rosterPath);
        var (roster, stoppedAt) = SimpleMethod.Fill(rosterCase);
        if (stoppedAt is not null)
        {
            var needed = rosterCase.NeedOf(stoppedAt.Day, stoppedAt.Shift).People;
            var who = stoppedAt.Skill is null ? "nobody else" : $"nobody else with the skill {stoppedAt.Skill}";
            var reason = stoppedAt.PeopleSoFar == needed
                ? $"no place is left for someone with the skill {stoppedAt.Skill}"
                : $"{who} is allowed to work it";
            error.WriteLine(
                $"No roster: the {stoppedAt.Shift.LongName()} on {RosterDays.LongName(stoppedAt.Day)} "
                + $"needs {needed} and has {stoppedAt.PeopleSoFar}, and {reason}.");
            return NotKept;
        }

        SaveAndPrint(rosterPath, rosterCase, roster, madeBy: "the simple method", output);
        return Kept;
    }

    /// <summary>
    /// Reads the case in one file, when a roster for it may be saved to the other.
    /// Neither path is empty.
    /// </summary>
    private static RosterCase ReadCaseToFill(string casePath, string rosterPath)
    {
        var rosterCase = CaseFile.Read(casePath);
        return Path.GetFullPath(rosterPath) == Path.GetFullPath(casePath)
            ? throw new RosterFileException(rosterPath, "this is the case file; name another file for the roster.")
            : rosterCase;
    }

    /// <summary>
    /// Saves a roster that keeps every hard rule, and prints it with its shares, the shifts a skill keeps people from,
    /// its points and its missed wishes.
    /// </summary>
    private static void SaveAndPrint(
        string rosterPath, RosterCase rosterCase, DutyRoster roster, string madeBy, TextWriter output)
    {
        RosterFile.Write(rosterPath, rosterCase, roster);

        var score = new RosterScore(rosterCase, roster);
        output.WriteLine($"Roster for {rosterCase.Name}, made by {madeBy}");
        output.WriteLine();
        RosterReport.WriteTable(output, rosterCase, roster);
        output.WriteLine();
        RosterReport.WriteShares(output, rosterCase, score);
        RosterReport.WriteSkillLimits(output, rosterCase);
        output.WriteLine();
        RosterReport.WriteWishes(output, rosterCase, score);
        output.WriteLine();
        output.WriteLine($"Saved to {rosterPath}");
    }

    /// <summary>
    /// Prints the broken hard rules, the points and the missed wishes of a saved roster, and returns the exit code.
    /// </summary>
    private static int Check(string casePath, string rosterPath, TextWriter output)
    {
        var rosterCase = CaseFile.Read(casePath);
        var roster = RosterFile.Read(rosterPath, rosterCase);
        var broken = HardRules.FindBroken(rosterCase, roster);

        RosterReport.WriteHardRules(output, broken);
        output.WriteLine();
        RosterReport.WriteWishes(output, rosterCase, new RosterScore(rosterCase, roster));
        return broken.Count == 0 ? Kept : NotKept;
    }
}
