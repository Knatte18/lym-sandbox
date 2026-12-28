// ProgramRun.cs runs the roster program's command line in a test and writes the roster files it reads.

using System.Diagnostics;

namespace LymCsharp.Roster.Tests;

/// <summary>
/// The result of one run of the program.
/// </summary>
internal sealed record ProgramRun(int ExitCode, string Output, string Error)
{
    /// <summary>
    /// Runs the program with the given arguments.
    /// </summary>
    public static ProgramRun With(params string[] args)
    {
        var output = new StringWriter { NewLine = "\n" };
        var error = new StringWriter { NewLine = "\n" };
        var exitCode = RosterCommand.Run(args, output, error);
        return new ProgramRun(exitCode, output.ToString(), error.ToString());
    }

    /// <summary>
    /// Runs the program with the given arguments in a process of its own, and returns its exit code.
    /// </summary>
    public static int ExitCodeOfNewProcess(params string[] args)
    {
        var program = ShippedFile($"{typeof(RosterCommand).Assembly.GetName().Name}.dll");
        using var process = Process.Start("dotnet", [program, .. args]);
        process.WaitForExit();
        return process.ExitCode;
    }

    /// <summary>
    /// Returns the path of a file the tests ship with, such as "cases/mini.json".
    /// </summary>
    public static string ShippedFile(string relativePath) =>
        Path.Combine(TestContext.CurrentContext.TestDirectory, relativePath);

    /// <summary>
    /// Writes a roster file from one row per person: the name, and then one letter per day.
    /// The letters are D, E and N for the shifts, X for both D and N, and a dot for no shift.
    /// Spaces between the days are for the reader only.
    /// </summary>
    public static void WriteRoster(string path, string[] rows)
    {
        var people = rows
            .Select(row => row.Split(' ', 2))
            .Select(parts => (Name: parts[0], Days: parts[1].Replace(" ", "")))
            .ToList();
        string[] weekdays = ["Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"];
        var lines = Enumerable.Range(0, people[0].Days.Length).Select(day =>
            $$"""{"day":"W{{day / 7 + 1}}-{{weekdays[day % 7]}}","D":[{{Names(day, "DX")}}],"E":[{{Names(day, "E")}}],"N":[{{Names(day, "NX")}}]}""");
        File.WriteAllText(path, $$"""{"days":[{{string.Join(",", lines)}}]}""");

        string Names(int day, string letters) => string.Join(
            ",", people.Where(person => letters.Contains(person.Days[day])).Select(person => $"\"{person.Name}\""));
    }
}
