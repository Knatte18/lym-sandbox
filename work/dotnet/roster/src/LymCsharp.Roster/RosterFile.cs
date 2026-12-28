// RosterFile.cs reads and writes roster files, which list the people on each shift.

using System.Text.Encodings.Web;
using System.Text.Json;
using System.Text.Json.Serialization;

namespace LymCsharp.Roster;

/// <summary>
/// The roster file format: one line per day, with the names of the people on each of its shifts.
/// </summary>
public static class RosterFile
{
    private static readonly JsonSerializerOptions LineOptions = new()
    {
        PropertyNamingPolicy = JsonNamingPolicy.CamelCase,
        Encoder = JavaScriptEncoder.UnsafeRelaxedJsonEscaping,
    };

    /// <summary>
    /// Reads a roster for a case.
    /// The file names every day of the case once and only people of the case, but the roster may break any hard rule.
    /// </summary>
    public static DutyRoster Read(string path, RosterCase rosterCase)
    {
        var lines = JsonFile.Read<RosterContent>(path).Days;
        var expectedDays = Enumerable.Range(0, rosterCase.Days).Select(RosterDays.ShortName).ToList();
        if (!lines.Select(line => line.Day).SequenceEqual(expectedDays))
        {
            throw new RosterFileException(
                path, $"\"days\" must name each day from {expectedDays[0]} to {expectedDays[^1]} once, in order.");
        }

        var people = rosterCase.People.ToDictionary(person => person.Name);
        var roster = new DutyRoster(rosterCase.Days);
        for (var day = 0; day < lines.Count; day++)
        {
            foreach (var shift in Shifts.All)
            {
                foreach (var name in lines[day].NamesOn(shift))
                {
                    if (!people.TryGetValue(name, out var person))
                    {
                        throw new RosterFileException(path, $"{VisibleText.Quote(name)} on {expectedDays[day]} is not in the case.");
                    }

                    if (roster.PeopleOn(day, shift).Contains(person))
                    {
                        throw new RosterFileException(
                            path, $"\"{name}\" is twice on the {shift.LongName()} on {expectedDays[day]}.");
                    }

                    roster.Assign(person, day, shift);
                }
            }
        }

        return roster;
    }

    /// <summary>
    /// Saves a roster for a case, in place of any file at the path, and creates the path's directory when it is missing.
    /// </summary>
    public static void Write(string path, RosterCase rosterCase, DutyRoster roster)
    {
        var lines = Enumerable.Range(0, rosterCase.Days).Select(day => new DayLine(
            RosterDays.ShortName(day),
            NamesInFileOrder(day, Shift.Day),
            NamesInFileOrder(day, Shift.Evening),
            NamesInFileOrder(day, Shift.Night)));
        var content = "{\n  \"days\": [\n"
                      + string.Join(",\n", lines.Select(line => "    " + JsonSerializer.Serialize(line, LineOptions)))
                      + "\n  ]\n}\n";
        try
        {
            Directory.CreateDirectory(Path.GetDirectoryName(Path.GetFullPath(path)) ?? path);
            File.WriteAllText(path, content);
        }
        catch (Exception problem) when (JsonFile.IsFileProblem(problem))
        {
            throw new RosterFileException(path, problem.Message, problem);
        }

        // Returns the names of the people on a shift, in the order of the case.
        List<string> NamesInFileOrder(int day, Shift shift) =>
            [.. rosterCase.People.Where(roster.PeopleOn(day, shift).Contains).Select(person => person.Name)];
    }

    /// <summary>
    /// The content of a roster file: one line per day, in order.
    /// </summary>
    private sealed record RosterContent(List<DayLine> Days);

    /// <summary>
    /// The names of the people on each shift of one day, under the name of the day.
    /// </summary>
    private sealed record DayLine(
        string Day,
        [property: JsonPropertyName("D")] List<string> OnDay,
        [property: JsonPropertyName("E")] List<string> OnEvening,
        [property: JsonPropertyName("N")] List<string> OnNight)
    {
        /// <summary>
        /// Returns the names of the people on a shift of the day.
        /// </summary>
        public List<string> NamesOn(Shift shift) => shift switch
        {
            Shift.Day => OnDay,
            Shift.Evening => OnEvening,
            _ => OnNight,
        };
    }
}
