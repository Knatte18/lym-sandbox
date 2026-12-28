// PlanCommandTests.cs tests the plan command: the rosters it finds, what it prints and what it says when it finds none.

using System.Text.Json;

namespace LymCsharp.Roster.Tests;

public class PlanCommandTests
{
    private string _directory = null!;
    private string _rosterPath = null!;

    [SetUp]
    public void CreateDirectory()
    {
        _directory = Directory.CreateTempSubdirectory("roster-plan-").FullName;
        _rosterPath = Path.Combine(_directory, "new", "roster.json");
    }

    [TearDown]
    public void RemoveDirectory()
    {
        Directory.Delete(_directory, recursive: true);
    }

    [Test]
    public void PlanPrintsEachPersonsCountsBesideTheirShares()
    {
        var run = ProgramRun.With("plan", ProgramRun.ShippedFile("cases/mini.json"), _rosterPath);

        Assert.That(run.ExitCode, Is.EqualTo(0));
        using var saved = JsonDocument.Parse(File.ReadAllText(_rosterPath));
        var days = saved.RootElement.GetProperty("days").EnumerateArray().ToList();
        Assert.Multiple(() =>
        {
            Assert.That(run.Output, Does.Contain(RowOf("Ann", "2.25", "1.28", "0.96", "3.53")));
            Assert.That(run.Output, Does.Contain(RowOf("Bo", "2.25", "1.28", "0.96", "3.53")));
            Assert.That(run.Output, Does.Contain(RowOf("Cy", "1.35", "0.77", "0.58", "2.12")));
            Assert.That(run.Output, Does.Contain(RowOf("Di", "1.16", "0.66", "0.50", "1.82")));
        });

        // Returns the line that shows the shifts of each kind a person has in the saved file, where nobody works evenings.
        string RowOf(string name, string dayShare, string nightShare, string weekendShare, string allShare)
        {
            var dayShifts = days.Sum(day => CountOn(day, "D"));
            var nights = days.Sum(day => CountOn(day, "N"));
            var weekend = days.TakeLast(2).Sum(CountAll);
            return $"\n{name,-5}{dayShifts,6}{dayShare,7}{0,6}{"0.00",7}{nights,6}{nightShare,7}"
                   + $"{weekend,6}{weekendShare,7}{days.Sum(CountAll),6}{allShare,7}\n";

            int CountAll(JsonElement day) => CountOn(day, "D") + CountOn(day, "E") + CountOn(day, "N");

            int CountOn(JsonElement day, string shift) =>
                day.GetProperty(shift).EnumerateArray().Count(person => person.GetString() == name);
        }
    }

    [Test]
    public void PlanSharesDayAndEveningShiftsEvenlyAndNamesTheSkillThatKeepsPeopleFromNights()
    {
        string[] leads = ["Ann", "Bo", "Cy", "Di", "Eva", "Finn"];
        string[] others = ["Gry", "Hal"];
        var people = leads.Select(name => $$"""{ "name": "{{name}}", "contract": 5, "skills": ["lead"] }""")
            .Concat(others.Select(name => $$"""{ "name": "{{name}}", "contract": 5 }"""));
        var casePath = Path.Combine(_directory, "case.json");
        File.WriteAllText(
            casePath,
            $$"""
            {
              "name": "night-leads",
              "weeks": 4,
              "needs": [
                { "days": ["all"], "shift": "D", "people": 1 },
                { "days": ["all"], "shift": "E", "people": 1 },
                { "days": ["all"], "shift": "N", "people": 1, "skills": { "lead": 1 } }
              ],
              "people": [{{string.Join(",", people)}}]
            }
            """);

        var run = ProgramRun.With("plan", casePath, _rosterPath);

        Assert.That(run.ExitCode, Is.EqualTo(0));
        using var saved = JsonDocument.Parse(File.ReadAllText(_rosterPath));
        var days = saved.RootElement.GetProperty("days").EnumerateArray().ToList();
        Assert.Multiple(() =>
        {
            foreach (var name in leads.Concat(others))
            {
                Assert.That(CountOf(name, "D") - CountOf(name, "E"), Is.InRange(-2, 2), name);
            }

            Assert.That(run.Output, Does.Match("night shift on 28 of 28 days: .*\\blead\\b.*\\n.*: Gry, Hal\\n"));
            Assert.That(run.Output, Does.Match("Gry: nights 0, share 3.50 \\(15 points\\); 28 of 28 nights .*\\blead\\n"));
        });

        // Returns how many times a person works a shift in the saved file.
        int CountOf(string name, string shift) =>
            days.Sum(day => day.GetProperty(shift).EnumerateArray().Count(person => person.GetString() == name));
    }

    [TestCase(
        null, "4, people: 4",
        TestName = "Plan breaks four holiday days of four people when short staffed")]
    [TestCase(
        """
        { "name": "Ann", "contract": 3 },
        { "name": "Bo", "contract": 4, "holiday": ["W1", "W2", "W3", "W4"] }
        """,
        "16, people: 1",
        TestName = "Plan breaks holiday days before it breaks a hard rule")]
    [TestCase(
        """
        { "name": "Ann", "contract": 5, "holiday": ["all"] },
        { "name": "Bo", "contract": 5 }
        """,
        "8, people: 1",
        TestName = "Plan breaks no more holiday days than the contracts force")]
    public void PlanBreaksTheFewestHolidayDays(string? people, string expected)
    {
        var casePath = ProgramRun.ShippedFile("cases/short-staffed.json");
        if (people is not null)
        {
            casePath = Path.Combine(_directory, "case.json");
            File.WriteAllText(
                casePath,
                $$"""
                {
                  "name": "short",
                  "weeks": 4,
                  "needs": [{ "days": ["all"], "shift": "D", "people": 1 }],
                  "people": [{{people}}]
                }
                """);
        }

        var run = ProgramRun.With("plan", casePath, _rosterPath);
        var check = ProgramRun.With("check", casePath, _rosterPath);

        Assert.Multiple(() =>
        {
            Assert.That(run.ExitCode, Is.EqualTo(0));
            Assert.That(run.Output, Does.Contain($"\nBroken holiday days: {expected}\n").And.Contain("fewest"));
            Assert.That(check.ExitCode, Is.EqualTo(0));
        });
    }

    [TestCase(
        null, "night shift on Wednesday of week 2\\b.*\\b3\\b.*\\b2\\b",
        TestName = "Plan names a shift that needs more people than can work")]
    [TestCase(
        """{ "days": ["W1-Mon"], "shift": "D", "people": 1, "skills": { "lead": 1 } }""",
        "day shift on Monday of week 1\\b.*\\b1\\b.*\\blead\\b.*\\b0\\b",
        TestName = "Plan names a shift that needs more people with a skill than can work")]
    [TestCase(
        """
        { "days": ["W1-Mon"], "shift": "D", "people": 1 },
        { "days": ["W1-Mon"], "shift": "E", "people": 1 }
        """,
        "Monday of week 1\\b.*\\b2\\b.*\\b1\\b",
        TestName = "Plan names a day whose shifts together need more people than can work")]
    [TestCase(
        """{ "days": ["all"], "shift": "N", "people": 1 }""",
        "found.*night shift",
        TestName = "Plan names the hardest shift when only the search finds no roster")]
    public void PlanSavesNothingAndNamesWhatCannotBeFilled(string? needs, string expected)
    {
        var casePath = ProgramRun.ShippedFile("cases/impossible.json");
        if (needs is not null)
        {
            casePath = Path.Combine(_directory, "case.json");
            File.WriteAllText(
                casePath,
                $$"""
                {
                  "name": "unfillable",
                  "weeks": 1,
                  "needs": [{{needs}}],
                  "people": [
                    { "name": "Ann", "contract": 3, "skills": ["lead"], "absent": ["W1-Mon"] },
                    { "name": "Bo", "contract": 3 }
                  ]
                }
                """);
        }

        var run = ProgramRun.With("plan", casePath, _rosterPath);

        Assert.Multiple(() =>
        {
            Assert.That(run.ExitCode, Is.EqualTo(1));
            Assert.That(run.Error, Does.Match(expected));
            Assert.That(File.Exists(_rosterPath), Is.False);
        });
    }

    [Test]
    [Category("Slow")]
    public void PlanGivesTheSameRosterInTwoProcesses()
    {
        var casePath = ProgramRun.ShippedFile("cases/tight.json");
        var otherPath = Path.Combine(_directory, "other.json");

        Assert.That(ProgramRun.ExitCodeOfNewProcess("plan", casePath, _rosterPath), Is.EqualTo(0));
        Assert.That(ProgramRun.ExitCodeOfNewProcess("plan", casePath, otherPath), Is.EqualTo(0));

        Assert.That(File.ReadAllText(otherPath), Is.EqualTo(File.ReadAllText(_rosterPath)));
    }
}
