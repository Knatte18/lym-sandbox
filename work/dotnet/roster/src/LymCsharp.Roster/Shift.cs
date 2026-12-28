// Shift.cs defines the three shifts of a day, their hours and their names.

namespace LymCsharp.Roster;

/// <summary>
/// One of the three shifts that start on a day, in the order they start.
/// </summary>
public enum Shift
{
    Day,
    Evening,
    Night,
}

/// <summary>
/// The hours and names of the shifts.
/// </summary>
public static class Shifts
{
    /// <summary>
    /// Every shift of a day, in the order they start.
    /// </summary>
    public static readonly IReadOnlyList<Shift> All = [Shift.Day, Shift.Evening, Shift.Night];

    private const int ShiftHours = 8;
    private const int LeastHoursOff = 11;

    /// <summary>
    /// Returns the letter that stands for the shift in files and tables: D, E or N.
    /// </summary>
    public static string Letter(this Shift shift) => shift switch
    {
        Shift.Day => "D",
        Shift.Evening => "E",
        _ => "N",
    };

    /// <summary>
    /// Returns the name of the shift in running text, such as "night shift".
    /// </summary>
    public static string LongName(this Shift shift) => shift switch
    {
        Shift.Day => "day shift",
        Shift.Evening => "evening shift",
        _ => "night shift",
    };

    /// <summary>
    /// Reports whether a person who works one shift has enough hours off before another shift on the next day.
    /// </summary>
    public static bool LeavesRestBefore(this Shift shift, Shift nextDaysShift) =>
        24 + StartHour(nextDaysShift) - (StartHour(shift) + ShiftHours) >= LeastHoursOff;

    /// <summary>
    /// Returns the hour of the day at which the shift starts.
    /// </summary>
    private static int StartHour(Shift shift) => shift switch
    {
        Shift.Day => 7,
        Shift.Evening => 15,
        _ => 23,
    };
}
