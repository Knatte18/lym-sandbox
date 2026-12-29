// CheckCommandTests.cs tests the check command: the hard rules, the points and unreadable input.

namespace LymCsharp.Roster.Tests;

public class CheckCommandTests
{
    private const string TwoWeekCase =
        """
        {
          "name": "two-weeks",
          "weeks": 2,
          "needs": [
            { "days": ["all"], "shift": "D", "people": 1 },
            { "days": ["W1-Mon"], "shift": "N", "people": 1 },
            { "days": ["W2-Thu"], "shift": "D", "people": 1, "skills": { "lead": 1 } }
          ],
          "people": [
            { "name": "Ann", "contract": 5, "skills": ["lead"] },
            { "name": "Bo", "contract": 5 },
            { "name": "Cy", "contract": 4, "absent": ["W1-Wed"] },
            { "name": "Di", "contract": 5, "skills": ["lead"] }
          ]
        }
        """;

    // A case with one need, for the evening shift on W1-Tue, whose numbers stand between the two parts.
    private const string BeforeNeed =
        """{ "name": "t", "weeks": 1, "needs": [{ "days": ["W1-Tue"], "shift": "E", """;

    private const string AfterNeed = """ }], "people": [{ "name": "Kim", "contract": 5 }] }""";

    // A case with two people, of whom the second has the name between the two parts.
    private const string BeforeName =
        """{ "name": "t", "weeks": 1, "needs": [], "people": [{ "name": "Kim", "contract": 5 }, { "contract": 5, "name": """ + " \"";

    private const string AfterName = "\" }] }";

    private string _directory = null!;
    private string _casePath = null!;
    private string _rosterPath = null!;

    [SetUp]
    public void CreateDirectory()
    {
        _directory = Directory.CreateTempSubdirectory("roster-check-").FullName;
        _casePath = Path.Combine(_directory, "case.json");
        _rosterPath = Path.Combine(_directory, "roster.json");
    }

    [TearDown]
    public void RemoveDirectory()
    {
        Directory.Delete(_directory, recursive: true);
    }

    [TestCase(
        "DDDDD.. .......", ".....DD DDD....", "N...... .......", "....... ...DDDD",
        "Every hard rule is kept.",
        TestName = "Check accepts a roster that keeps every hard rule")]
    [TestCase(
        "DDDDD.. .......", ".....DD DDD....", "....... .......", "....... ...DDDD",
        "Broken hard rules: 1\n  Number of people: the night shift on Monday of week 1 has 0 and needs exactly 1.",
        TestName = "Check names a shift with the wrong number of people")]
    [TestCase(
        ".DDDD.. .......", ".....DD DDD....", "....... .......", "X...... ...DDDD",
        "Broken hard rules: 1\n  One shift a day: Di works 2 shifts on Monday of week 1.",
        TestName = "Check names two shifts on one day")]
    [TestCase(
        "D.DDD.. .......", ".....DD DDD....", "ND..... .......", "....... ...DDDD",
        "Broken hard rules: 1\n  11 hours off: Cy has too little rest between "
        + "the night shift on Monday of week 1 and the day shift on Tuesday of week 1.",
        TestName = "Check names too little rest")]
    [TestCase(
        "DDDD... .......", "....DDD DDD....", "N...... .......", "....... ...DDDD",
        "Broken hard rules: 1\n  5 days in a row: Bo works 6 days in a row, from Friday of week 1 to Wednesday of week 2.",
        TestName = "Check names a run of days across a week end")]
    [TestCase(
        "DDDDD.. .......", ".....DD .......", "N...... DDD.DD.", "....... ...D..D",
        "Broken hard rules: 1\n  Contract: Cy works 5 shifts in week 2, and the contract gives 4.",
        TestName = "Check names a week beyond the contract")]
    [TestCase(
        "DD.DD.. .......", ".....DD DDD....", "N.D.... .......", "....... ...DDDD",
        "Broken hard rules: 1\n  Fixed absence: Cy works on Wednesday of week 1, a day of fixed absence.",
        TestName = "Check names work on a day of fixed absence")]
    [TestCase(
        "DDDDD.. .......", ".....DD DDD....", "N...... ...D...", "....... ....DDD",
        "Broken hard rules: 1\n  Skill: the day shift on Thursday of week 2 has 0 with the skill lead and needs at least 1.",
        TestName = "Check names a shift without the skill it needs")]
    public void CheckNamesEachBrokenHardRule(string ann, string bo, string cy, string di, string expected)
    {
        File.WriteAllText(_casePath, TwoWeekCase);
        ProgramRun.WriteRoster(_rosterPath, [$"Ann {ann}", $"Bo {bo}", $"Cy {cy}", $"Di {di}"]);

        var run = ProgramRun.With("check", _casePath, _rosterPath);

        Assert.Multiple(() =>
        {
            Assert.That(run.Output.Split("\n\n")[0], Is.EqualTo(expected));
            Assert.That(run.ExitCode, Is.EqualTo(expected == "Every hard rule is kept." ? 0 : 1));
        });
    }

    [Test]
    public void CheckGivesTheSecondWorkedExample35Points()
    {
        ProgramRun.WriteRoster(_rosterPath, ["Ann N.DD.DD", "Bo .DN.NN.", "Cy D...D..", "Di ......."]);

        var run = ProgramRun.With("check", ProgramRun.ShippedFile("cases/mini.json"), _rosterPath);

        Assert.Multiple(() =>
        {
            Assert.That(run.ExitCode, Is.EqualTo(0));
            Assert.That(run.Output, Is.EqualTo(
                """
                Every hard rule is kept.

                Points for missed wishes: 35 (fewer is better, 0 is perfect)
                  Days off asked for              10
                  Nights shared fairly             5
                  Weekend shifts shared fairly     4
                  All shifts shared fairly         8
                  Single days                      8

                Broken holiday days: 0, people: 0

                Other missed wishes:
                  Ann: weekend shifts 2, share 0.96 (4 points)
                  Ann: all shifts 5, share 3.53 (4 points)
                  Ann: single days W1-Tue, W1-Fri (4 points)
                  Bo: works on W1-Tue, asked to be off (10 points)
                  Bo: nights 3, share 1.28 (5 points)
                  Bo: single days W1-Thu (2 points)
                  Cy: single days W1-Fri (2 points)
                  Di: all shifts 0, share 1.82 (4 points)

                """));
        });
    }

    [Test]
    public void CheckAcceptsAHandMadeShortStaffedRosterThatBreaksFourHolidayDaysOfFourPeople()
    {
        var run = ProgramRun.With(
            "check",
            ProgramRun.ShippedFile("cases/short-staffed.json"),
            ProgramRun.ShippedFile("testdata/short-staffed-by-hand.json"));

        Assert.Multiple(() =>
        {
            Assert.That(run.ExitCode, Is.EqualTo(0));
            Assert.That(run.Output, Does.Contain(
                """
                Broken holiday days: 4, people: 4
                  Bjorn: W2-Tue
                  Clara: W2-Tue
                  David: W2-Fri
                  Grete: W2-Fri

                """));
        });
    }

    [TestCase("{", "{\"days\":[]}", "case.json", TestName = "{m}(a case that is not JSON)")]
    [TestCase(null, "{\"days\":[]}", "case.json", TestName = "{m}(a missing case)")]
    [TestCase(
        "{\"name\":\"t\",}", "{\"days\":[]}", "line 1, character 13: there is a comma too many",
        TestName = "{m}(a comma too many)")]
    [TestCase(
        "{\n\"name\": \"t\", \"weeks\": 1, \"needs\": [],\n\"people\": [{ \"name\": \"Kim\", \"contract\": 5, \"daysoff\": [] }] }",
        "{\"days\":[]}", "line 3: the key \"daysoff\" is unknown",
        TestName = "{m}(a misspelled key)")]
    [TestCase(
        BeforeNeed + "\"people\": 1, \"skills\": { \"lead\": 2 }" + AfterNeed, "{\"days\":[]}",
        "shift \"E\" on \"W1-Tue\": the skill \"lead\" is asked of 2 people",
        TestName = "{m}(a need for more people with a skill than people)")]
    [TestCase(
        BeforeNeed + "\"people\": 2147483647" + AfterNeed, "{\"days\":[]}", "shift \"E\" on \"W1-Tue\": \"people\" is 2147483647",
        TestName = "{m}(a need too large to add up)")]
    [TestCase(
        BeforeNeed + "\"people\": 2.5" + AfterNeed, "{\"days\":[]}",
        "\"people\" is 2.5, and must be a whole number, written in digits only.",
        TestName = "{m}(a need that is not a whole number)")]
    [TestCase(
        BeforeName + "Bo\\nEvery hard rule is kept." + AfterName, "{\"days\":[]}", "\"Bo\\nEvery hard rule is kept.\"",
        TestName = "{m}(a name with a line break)")]
    [TestCase(
        BeforeName + "a\\uFFFEb" + AfterName, "{\"days\":[]}", "\"a\\uFFFEb\" holds a character that the program does not know",
        TestName = "{m}(a name with a character that Unicode gives no meaning)")]
    [TestCase(
        BeforeName + "Kim " + AfterName, "{\"days\":[]}", "\"Kim \" has a space",
        TestName = "{m}(a name with a space at the end)")]
    [TestCase(
        BeforeName + "\\u200b" + AfterName, "{\"days\":[]}", "\"\\u200B\" shows nothing",
        TestName = "{m}(a name that cannot be seen)")]
    [TestCase(
        "{\"name\":\"a\\nb\",\"weeks\":1,\"needs\":[],\"people\":[]}", "{\"days\":[]}", "\"a\\nb\"",
        TestName = "{m}(a case name with a line break)")]
    [TestCase(TwoWeekCase, "{\"days\":[]}", "W1-Mon to W2-Sun", TestName = "{m}(a roster without all days)")]
    [TestCase(
        TwoWeekCase, "{\"days\":null}", "\"days\" is null; give it a value.",
        TestName = "{m}(a null for a key that cannot be left out)")]
    public void CheckExitsTwoAndNamesInputItCannotRead(string? caseText, string rosterText, string named)
    {
        if (caseText is not null)
        {
            File.WriteAllText(_casePath, caseText);
        }

        File.WriteAllText(_rosterPath, rosterText);

        var run = ProgramRun.With("check", _casePath, _rosterPath);

        Assert.Multiple(() =>
        {
            Assert.That(run.ExitCode, Is.EqualTo(2));
            Assert.That(run.Output, Is.Empty);
            Assert.That(run.Error, Does.Contain(named));
        });
    }
}
