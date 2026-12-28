// RosterDays.cs numbers the days of a roster and translates between those numbers and their names.

namespace LymCsharp.Roster;

/// <summary>
/// The days of a roster, numbered from 0 for the Monday of week 1.
/// </summary>
public static class RosterDays
{
    /// <summary>
    /// The number of days in a week.
    /// </summary>
    public const int PerWeek = 7;

    private const int FirstWeekendDay = 5;

    private static readonly string[] LongNames =
        ["Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday", "Sunday"];

    private static readonly string[] ShortNames = [.. LongNames.Select(name => name[..3])];

    /// <summary>
    /// Returns the name of a day as files and lists write it, such as "W2-Wed".
    /// </summary>
    public static string ShortName(int day) => $"W{day / PerWeek + 1}-{ShortNames[day % PerWeek]}";

    /// <summary>
    /// Returns the name of a day in running text, such as "Wednesday of week 2".
    /// </summary>
    public static string LongName(int day) => $"{LongNames[day % PerWeek]} of week {day / PerWeek + 1}";

    /// <summary>
    /// Reports whether a day is a Saturday or a Sunday.
    /// </summary>
    public static bool IsWeekend(int day) => day % PerWeek >= FirstWeekendDay;

    /// <summary>
    /// Finds the days a text names in a roster of the given number of weeks, and reports whether it names any.
    /// The text is "all", "weekdays", "weekends", a week such as "W2", a weekday of every week such as "Wed",
    /// one day such as "W2-Wed", or a span such as "W2-Wed to W2-Fri".
    /// </summary>
    public static bool TryParse(string text, int weeks, out IReadOnlyList<int> days)
    {
        var all = Enumerable.Range(0, weeks * PerWeek);
        var ends = text.Split(" to ");
        if (ends.Length == 2)
        {
            var first = all.Where(day => ShortName(day) == ends[0]).DefaultIfEmpty(int.MaxValue).Single();
            var last = all.Where(day => ShortName(day) == ends[1]).DefaultIfEmpty(int.MinValue).Single();
            days = [.. all.Where(day => day >= first && day <= last)];
            return days.Count > 0;
        }

        days = text switch
        {
            "all" => [.. all],
            "weekdays" => [.. all.Where(day => !IsWeekend(day))],
            "weekends" => [.. all.Where(IsWeekend)],
            _ => [.. all.Where(day => IsNamed(day, text))],
        };
        return days.Count > 0;
    }

    /// <summary>
    /// Reports whether a text names the day itself, its week or its weekday.
    /// </summary>
    private static bool IsNamed(int day, string text) =>
        text == ShortName(day) || text == $"W{day / PerWeek + 1}" || text == ShortNames[day % PerWeek];
}
