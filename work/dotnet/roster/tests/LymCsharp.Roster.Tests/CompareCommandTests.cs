// CompareCommandTests.cs tests the compare command: its exit codes, and the planned rosters of the comparison cases.

using System.Text.RegularExpressions;

namespace LymCsharp.Roster.Tests;

public class CompareCommandTests
{
    // Any roster for this case has the same two single days, which cost 4 points.
    private const string CaseWithOneRoster =
        """
        {
          "name": "forced",
          "weeks": 1,
          "needs": [{ "days": ["Mon", "Wed"], "shift": "D", "people": 1 }],
          "people": [{ "name": "Ann", "contract": 5 }]
        }
        """;

    private string _directory = null!;

    [SetUp]
    public void CreateDirectory()
    {
        _directory = Directory.CreateTempSubdirectory("roster-compare-").FullName;
    }

    [TearDown]
    public void RemoveDirectory()
    {
        Directory.Delete(_directory, recursive: true);
    }

    [TestCase(
        """{ "simplePoints": { "forced": 4 } }""", 0, "at most 50 % .*: NO", "^$",
        TestName = "Compare exits 0 and shows a missed percentage")]
    [TestCase(
        """{ "simplePoints": { "forced": 5 } }""", 1, "forced .*keeps every hard rule", "forced: .*\\b4\\b.*\\b5\\b",
        TestName = "Compare exits 1 when the points differ from the reference file")]
    [TestCase(
        """{ "simplePoints": { "gone": 7, "forced": 4 } }""", 1, "forced .*keeps every hard rule", "gone: ",
        TestName = "Compare exits 1 when a listed case has no file")]
    [TestCase("{", 2, "^$", "reference.json", TestName = "Compare exits 2 when the reference file cannot be read")]
    public void CompareExitsWithTheCodeOfWhatItFinds(string reference, int exitCode, string output, string error)
    {
        File.WriteAllText(Path.Combine(_directory, "reference.json"), reference);
        File.WriteAllText(Path.Combine(_directory, "forced.json"), CaseWithOneRoster);

        var run = ProgramRun.With("compare", _directory);

        Assert.Multiple(() =>
        {
            Assert.That(run.ExitCode, Is.EqualTo(exitCode));
            Assert.That(run.Output, Does.Match(output));
            Assert.That(run.Error, Does.Match(error));
        });
    }

    [Test]
    [Category("Slow")]
    public void ComparePlansEveryComparisonCaseWithoutABrokenRuleOrHolidayDay()
    {
        var run = ProgramRun.With("compare", ProgramRun.ShippedFile("cases"));

        var rows = Regex.Matches(
            run.Output, @"^(\S+) +\d+ +\d+ +[\d.]+ +0 +[\d.]+  the planned roster keeps every hard rule$", RegexOptions.Multiline);
        Assert.Multiple(() =>
        {
            Assert.That(run.ExitCode, Is.EqualTo(0));
            Assert.That(
                rows.Select(row => row.Groups[1].Value),
                Is.EqualTo(new[] { "calm", "part-time", "medium", "busy", "large", "tight" }));
        });
    }
}
