// RosterCommand.cs reads the command line and runs the command it names.

namespace LymCsharp.Roster;

/// <summary>
/// The program's command line.
/// </summary>
public static class RosterCommand
{
    /// <summary>
    /// The exit code for a roster that keeps every hard rule.
    /// </summary>
    public const int Kept = 0;

    /// <summary>
    /// The exit code when no roster was found, or when a roster breaks a hard rule.
    /// </summary>
    public const int NotKept = 1;

    /// <summary>
    /// The exit code for arguments or files that cannot be used.
    /// </summary>
    public const int BadInput = 2;

    private const string Usage =
        """
        usage:
          simple <case file> <roster file>   make a roster with the simple method, and save it to the roster file
          check <case file> <roster file>    check a saved roster against its case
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
                case ["simple", var casePath, var rosterPath]:
                    return Simple(casePath, rosterPath, output, error);
                case ["check", var casePath, var rosterPath]:
                    return Check(casePath, rosterPath, output);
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
    /// Makes a roster for the case in one file with the simple method, saves it to the roster file, prints it
    /// and returns the exit code.
    /// When no roster is found, it prints why to the error writer and saves nothing.
    /// </summary>
    private static int Simple(string casePath, string rosterPath, TextWriter output, TextWriter error)
    {
        var rosterCase = CaseFile.Read(casePath);
        if (rosterPath.Length > 0 && Path.GetFullPath(rosterPath) == Path.GetFullPath(casePath))
        {
            throw new RosterFileException(rosterPath, "this is the case file; name another file for the roster.");
        }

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

        RosterFile.Write(rosterPath, rosterCase, roster);

        var score = new RosterScore(rosterCase, roster);
        output.WriteLine($"Roster for {rosterCase.Name}, made by the simple method");
        output.WriteLine();
        RosterReport.WriteTable(output, rosterCase, roster);
        output.WriteLine();
        RosterReport.WriteShares(output, rosterCase, score);
        output.WriteLine();
        RosterReport.WriteWishes(output, score);
        output.WriteLine();
        output.WriteLine($"Saved to {rosterPath}");
        return Kept;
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
        RosterReport.WriteWishes(output, new RosterScore(rosterCase, roster));
        return broken.Count == 0 ? Kept : NotKept;
    }
}
