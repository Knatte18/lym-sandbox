// SimpleCommandTests.cs tests the simple command: the roster it makes, what it prints and what it saves.

using System.Text.Json;

namespace LymCsharp.Roster.Tests;

public class SimpleCommandTests
{
    private string _directory = null!;

    [SetUp]
    public void CreateDirectory()
    {
        _directory = Directory.CreateTempSubdirectory("roster-simple-").FullName;
    }

    [TearDown]
    public void RemoveDirectory()
    {
        Directory.Delete(_directory, recursive: true);
    }

    [Test]
    public void SimplePrintsAndSavesTheFirstWorkedExampleWith18Points()
    {
        var rosterPath = Path.Combine(_directory, "new", "mini.json");

        var run = ProgramRun.With("simple", ProgramRun.ShippedFile("cases/mini.json"), rosterPath);

        Assert.Multiple(() =>
        {
            Assert.That(run.ExitCode, Is.EqualTo(0));
            Assert.That(run.Output, Is.EqualTo(
                $"""
                Roster for mini, made by the simple method

                     Week 1
                     M T W T F S S
                Ann  D . D . N . .
                Bo   N o . D . D .
                Cy   . D . . D N .
                Di   . . N . . h D

                D day 07-15, E evening 15-23, N night 23-07
                . free, o free as asked for, h holiday, a fixed absence

                        Day shifts     Evenings       Nights      Weekend   All shifts
                        has  share   has  share   has  share   has  share   has  share
                Ann       2   2.25     0   0.00     1   1.28     0   0.96     3   3.53
                Bo        2   2.25     0   0.00     1   1.28     1   0.96     3   3.53
                Cy        2   1.35     0   0.00     1   0.77     1   0.58     3   2.12
                Di        1   1.16     0   0.00     1   0.66     1   0.50     2   1.82

                Shifts that a skill keeps people from:
                  The day shift on 1 of 7 days: every place needs the skill lead.
                    Cannot work it then: Bo, Di

                Points for missed wishes: 18 (fewer is better, 0 is perfect)
                  Days off asked for               0
                  Nights shared fairly             0
                  Weekend shifts shared fairly     0
                  All shifts shared fairly         0
                  Single days                     18

                Broken holiday days: 0, people: 0

                Other missed wishes:
                  Ann: single days W1-Tue, W1-Wed, W1-Thu, W1-Fri (8 points)
                  Bo: single days W1-Thu, W1-Fri, W1-Sat (6 points)
                  Cy: single days W1-Tue (2 points)
                  Di: single days W1-Wed (2 points)

                Saved to {rosterPath}

                """));
            Assert.That(File.ReadAllText(rosterPath), Is.EqualTo(
                """
                {
                  "days": [
                    {"day":"W1-Mon","D":["Ann"],"E":[],"N":["Bo"]},
                    {"day":"W1-Tue","D":["Cy"],"E":[],"N":[]},
                    {"day":"W1-Wed","D":["Ann"],"E":[],"N":["Di"]},
                    {"day":"W1-Thu","D":["Bo"],"E":[],"N":[]},
                    {"day":"W1-Fri","D":["Cy"],"E":[],"N":["Ann"]},
                    {"day":"W1-Sat","D":["Bo"],"E":[],"N":["Cy"]},
                    {"day":"W1-Sun","D":["Di"],"E":[],"N":[]}
                  ]
                }

                """));
        });
    }

    [Test]
    public void SimpleCompletesEachComparisonCaseWithTheReferencePointsAndNoBrokenHoliday()
    {
        using var reference = JsonDocument.Parse(File.ReadAllText(ProgramRun.ShippedFile("cases/reference.json")));
        var points = reference.RootElement.GetProperty("simplePoints").EnumerateObject()
            .ToDictionary(entry => entry.Name, entry => entry.Value.GetInt32());

        Assert.That(points.Keys, Is.EqualTo(new[] { "calm", "part-time", "medium", "busy", "large", "tight" }));
        Assert.Multiple(() =>
        {
            foreach (var (name, expected) in points)
            {
                var casePath = ProgramRun.ShippedFile($"cases/{name}.json");
                var rosterPath = Path.Combine(_directory, $"{name}.json");

                var made = ProgramRun.With("simple", casePath, rosterPath);
                var check = ProgramRun.With("check", casePath, rosterPath);

                Assert.That(made.ExitCode, Is.EqualTo(0), name);
                Assert.That(made.Output, Does.Contain($"\nPoints for missed wishes: {expected} (").And
                    .Contain("\nBroken holiday days: 0, people: 0\n"), name);
                Assert.That(check.ExitCode, Is.EqualTo(0), name);
            }
        });
    }

    [Test]
    public void SimpleRefusesToSaveTheRosterOverTheCaseFile()
    {
        var casePath = Path.Combine(_directory, "mini.json");
        File.Copy(ProgramRun.ShippedFile("cases/mini.json"), casePath);
        var caseText = File.ReadAllText(casePath);

        var run = ProgramRun.With("simple", casePath, casePath);

        Assert.Multiple(() =>
        {
            Assert.That(run.ExitCode, Is.EqualTo(2));
            Assert.That(File.ReadAllText(casePath), Is.EqualTo(caseText));
        });
    }

    [Test]
    public void SimpleNamesTheShiftNobodyMayWorkAndSavesNothing()
    {
        var rosterPath = Path.Combine(_directory, "impossible.json");

        var run = ProgramRun.With("simple", ProgramRun.ShippedFile("cases/impossible.json"), rosterPath);

        Assert.Multiple(() =>
        {
            Assert.That(run.ExitCode, Is.EqualTo(1));
            Assert.That(run.Error, Is.EqualTo(
                "No roster: the evening shift on Wednesday of week 2 needs 1 and has 0, "
                + "and nobody else is allowed to work it.\n"));
            Assert.That(File.Exists(rosterPath), Is.False);
        });
    }
}
