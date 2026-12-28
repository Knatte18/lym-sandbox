// CaseFile.cs reads case files: the people, the needs and the wishes a roster is made from.

namespace LymCsharp.Roster;

/// <summary>
/// The case file format.
/// </summary>
public static class CaseFile
{
    private const int MostWeeks = 4;

    /// <summary>
    /// Reads the case a file holds.
    /// </summary>
    public static RosterCase Read(string path)
    {
        var content = JsonFile.Read<CaseContent>(path);
        if (content.Weeks is < 1 or > MostWeeks)
        {
            throw new RosterFileException(path, $"\"weeks\" is {content.Weeks}, and must be from 1 to {MostWeeks}.");
        }

        return new RosterCase(content.Name, content.Weeks, ReadPeople(path, content), ReadNeeds(path, content));
    }

    /// <summary>
    /// Returns the people of a case file's content, at least one, each with a name of their own.
    /// The path is that of the file, and the content's number of weeks must be one a case can have.
    /// </summary>
    private static List<Person> ReadPeople(string path, CaseContent content)
    {
        var people = new List<Person>();
        foreach (var line in content.People)
        {
            if (string.IsNullOrWhiteSpace(line.Name) || people.Any(person => person.Name == line.Name))
            {
                throw new RosterFileException(path, $"the name \"{line.Name}\" is empty or used twice.");
            }

            if (line.Contract is < 1 or > RosterDays.PerWeek)
            {
                throw new RosterFileException(
                    path, $"{line.Name} has the contract {line.Contract}, and it must be from 1 to {RosterDays.PerWeek}.");
            }

            people.Add(ReadPerson(path, line, content.Weeks));
        }

        return people.Count > 0 ? people : throw new RosterFileException(path, "\"people\" names nobody.");
    }

    /// <summary>
    /// Returns the person a line of a case file describes, in a roster of the given number of weeks.
    /// The path is that of the file, and the line's name and contract must be ones a person can have.
    /// </summary>
    private static Person ReadPerson(string path, PersonLine line, int weeks)
    {
        var daysOff = ReadDays(path, line.DaysOff ?? [], weeks);
        var holiday = ReadDays(path, line.Holiday ?? [], weeks);
        var absent = ReadDays(path, line.Absent ?? [], weeks);
        foreach (var day in daysOff.Intersect(holiday).Concat(daysOff.Intersect(absent)).Concat(holiday.Intersect(absent)))
        {
            throw new RosterFileException(
                path, $"{line.Name} has {RosterDays.ShortName(day)} in more than one of \"daysOff\", \"holiday\" and \"absent\".");
        }

        return new Person
        {
            Name = line.Name,
            ShiftsPerWeek = line.Contract,
            Skills = (line.Skills ?? []).ToHashSet(),
            DaysOff = daysOff,
            Holiday = holiday,
            Absent = absent,
        };
    }

    /// <summary>
    /// Returns what each shift of each day of a case needs, indexed by day and then by shift.
    /// The path is that of the file, and the content's number of weeks must be one a case can have.
    /// </summary>
    private static Need[,] ReadNeeds(string path, CaseContent content)
    {
        var needs = new Need[content.Weeks * RosterDays.PerWeek, Shifts.All.Count];
        foreach (var day in Enumerable.Range(0, needs.GetLength(0)))
        {
            foreach (var shift in Shifts.All)
            {
                needs[day, (int)shift] = new Need(0, new Dictionary<string, int>());
            }
        }

        foreach (var line in content.Needs)
        {
            var need = new Need(line.People, line.Skills ?? []);
            if (need.People < 0 || need.Skills.Values.Any(count => count < 1 || count > need.People))
            {
                throw new RosterFileException(
                    path, "a line of \"needs\" asks for fewer than 0 people, or for a skill of fewer than 1 or more than its people.");
            }

            var shift = ReadShift(path, line.Shift);
            foreach (var day in ReadDays(path, line.Days, content.Weeks))
            {
                needs[day, (int)shift] = need;
            }
        }

        return needs;
    }

    /// <summary>
    /// Returns the shift that a letter in the case file at the path stands for.
    /// </summary>
    private static Shift ReadShift(string path, string letter)
    {
        foreach (var shift in Shifts.All.Where(shift => shift.Letter() == letter))
        {
            return shift;
        }

        throw new RosterFileException(path, $"\"{letter}\" is no shift; write \"D\", \"E\" or \"N\".");
    }

    /// <summary>
    /// Returns the days that the texts of a list name together, in a roster of the given number of weeks.
    /// The path is that of the file the list stands in.
    /// </summary>
    private static HashSet<int> ReadDays(string path, List<string> texts, int weeks)
    {
        var days = new HashSet<int>();
        foreach (var text in texts)
        {
            if (!RosterDays.TryParse(text, weeks, out var named))
            {
                throw new RosterFileException(path, $"\"{text}\" names no day in a roster of {weeks} weeks.");
            }

            days.UnionWith(named);
        }

        return days;
    }

    /// <summary>
    /// The content of a case file.
    /// A later line of needs replaces an earlier one for the days and the shift it names,
    /// and a shift no line names needs nobody.
    /// </summary>
    private sealed record CaseContent(string Name, int Weeks, List<NeedLine> Needs, List<PersonLine> People);

    /// <summary>
    /// One line of needs: how many people one shift needs on some days, and how many of them with each skill.
    /// </summary>
    private sealed record NeedLine(List<string> Days, string Shift, int People, Dictionary<string, int>? Skills = null);

    /// <summary>
    /// One person as a case file describes them: the most shifts a week, the skills,
    /// and the days they ask to have off, wish for holiday or are absent.
    /// A list the file leaves out is null.
    /// </summary>
    private sealed record PersonLine(
        string Name,
        int Contract,
        List<string>? Skills = null,
        List<string>? DaysOff = null,
        List<string>? Holiday = null,
        List<string>? Absent = null);
}
