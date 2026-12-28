// CaseFile.cs reads case files: the people, the needs and the wishes a roster is made from.

namespace LymCsharp.Roster;

/// <summary>
/// The case file format.
/// </summary>
public static class CaseFile
{
    private const int MostWeeks = 4;
    private const int MostPeopleOnShift = 1000;

    /// <summary>
    /// Reads the case a file holds.
    /// </summary>
    public static RosterCase Read(string path)
    {
        var content = JsonFile.Read<CaseContent>(path);
        CheckName(path, "the case's name", content.Name);
        if (content.Weeks is < 1 or > MostWeeks)
        {
            throw new RosterFileException(path, $"\"weeks\" is {content.Weeks}, and must be from 1 to {MostWeeks}.");
        }

        return new RosterCase(content.Name, content.Weeks, ReadPeople(path, content), ReadNeeds(path, content));
    }

    /// <summary>
    /// Returns the people of a case file's content, at least one, each with a name that looks like no other.
    /// The path is that of the file, and the content's number of weeks must be one a case can have.
    /// </summary>
    private static List<Person> ReadPeople(string path, CaseContent content)
    {
        var people = new List<Person>();
        var namesByLook = new Dictionary<string, string>();
        foreach (var line in content.People)
        {
            CheckName(path, "the name", line.Name);
            var look = VisibleText.LookOf(line.Name);
            if (!namesByLook.TryAdd(look, line.Name))
            {
                throw new RosterFileException(
                    path,
                    namesByLook[look] == line.Name
                        ? $"the name {VisibleText.Quote(line.Name)} is used twice."
                        : $"the names {VisibleText.Quote(namesByLook[look])} and {VisibleText.Quote(line.Name)} look the same.");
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
        var daysOff = ReadDays(path, $"{line.Name}, \"daysOff\"", line.DaysOff ?? [], weeks);
        var holiday = ReadDays(path, $"{line.Name}, \"holiday\"", line.Holiday ?? [], weeks);
        var absent = ReadDays(path, $"{line.Name}, \"absent\"", line.Absent ?? [], weeks);
        foreach (var day in daysOff.Intersect(holiday).Concat(daysOff.Intersect(absent)).Concat(holiday.Intersect(absent)))
        {
            throw new RosterFileException(
                path, $"{line.Name} has {RosterDays.ShortName(day)} in more than one of \"daysOff\", \"holiday\" and \"absent\".");
        }

        foreach (var skill in line.Skills ?? [])
        {
            CheckName(path, $"{line.Name}: the skill", skill);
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

        foreach (var (index, line) in content.Needs.Index())
        {
            var place = $"entry {index + 1} of \"needs\", shift {VisibleText.Quote(line.Shift)} "
                        + $"on {string.Join(", ", line.Days.Select(VisibleText.Quote))}";
            var need = ReadNeed(path, place, line);
            var shift = ReadShift(path, place, line.Shift);
            foreach (var day in ReadDays(path, place, line.Days, content.Weeks))
            {
                needs[day, (int)shift] = need;
            }
        }

        return needs;
    }

    /// <summary>
    /// Returns the number of people and of skills that a line of needs asks for.
    /// The place names the line in the file at the path.
    /// </summary>
    private static Need ReadNeed(string path, string place, NeedLine line)
    {
        if (line.People is < 0 or > MostPeopleOnShift)
        {
            throw new RosterFileException(
                path, $"{place}: \"people\" is {line.People}, and must be from 0 to {MostPeopleOnShift}.");
        }

        foreach (var (skill, count) in line.Skills ?? [])
        {
            CheckName(path, $"{place}: the skill", skill);
            if (count < 1)
            {
                throw new RosterFileException(
                    path, $"{place}: the skill {VisibleText.Quote(skill)} is asked of {count} people, and must be of at least 1.");
            }

            if (count > line.People)
            {
                throw new RosterFileException(
                    path,
                    $"{place}: the skill {VisibleText.Quote(skill)} is asked of {count} people, "
                    + $"and the shift has only {line.People} in all.");
            }
        }

        return new Need(line.People, line.Skills ?? []);
    }

    /// <summary>
    /// Checks that a name in the file at the path can be shown in a table.
    /// The subject says whose name it is, such as "the name".
    /// </summary>
    private static void CheckName(string path, string subject, string name)
    {
        if (VisibleText.FindFault(name) is { } fault)
        {
            throw new RosterFileException(path, $"{subject} {VisibleText.Quote(name)} {fault}.");
        }
    }

    /// <summary>
    /// Returns the shift that a letter stands for.
    /// The place says where in the file at the path the letter stands.
    /// </summary>
    private static Shift ReadShift(string path, string place, string letter)
    {
        foreach (var shift in Shifts.All.Where(shift => shift.Letter() == letter))
        {
            return shift;
        }

        throw new RosterFileException(path, $"{place}: {VisibleText.Quote(letter)} is no shift; write \"D\", \"E\" or \"N\".");
    }

    /// <summary>
    /// Returns the days that the texts of a list name together, in a roster of the given number of weeks.
    /// The place says where in the file at the path the list stands.
    /// </summary>
    private static HashSet<int> ReadDays(string path, string place, List<string> texts, int weeks)
    {
        var days = new HashSet<int>();
        foreach (var text in texts)
        {
            if (!RosterDays.TryParse(text, weeks, out var named))
            {
                var length = weeks == 1 ? "1 week" : $"{weeks} weeks";
                throw new RosterFileException(
                    path, $"{place}: {VisibleText.Quote(text)} names no day in a roster of {length}.");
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
