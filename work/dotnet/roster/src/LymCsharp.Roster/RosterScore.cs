// RosterScore.cs counts the missed wishes of a roster and gives them points.

namespace LymCsharp.Roster;

/// <summary>
/// The wishes of one person that a roster misses, and their points.
/// Day and evening shifts away from their shares cost no points.
/// </summary>
public sealed record PersonScore(
    Person Person,
    IReadOnlyList<int> BrokenHoliday,
    IReadOnlyList<int> WorkedDaysOff,
    FairShare DayShifts,
    FairShare Evenings,
    FairShare Nights,
    FairShare WeekendShifts,
    FairShare AllShifts,
    IReadOnlyList<int> SingleDays)
{
    public long DayOffPoints => WishPoints.ForDaysOff(WorkedDaysOff.Count);

    public long NightPoints => WishPoints.ForNights(Nights);

    public long WeekendPoints => WishPoints.ForWeekendShifts(WeekendShifts);

    public long ShiftPoints => WishPoints.ForAllShifts(AllShifts);

    public long SingleDayPoints => WishPoints.ForSingleDays(SingleDays.Count);

    public long Points => DayOffPoints + NightPoints + WeekendPoints + ShiftPoints + SingleDayPoints;
}

/// <summary>
/// The points each kind of missed wish costs one person.
/// </summary>
internal static class WishPoints
{
    /// <summary>
    /// Returns the points for a number of worked days off: 10 for the first, 20 for the second, and so on.
    /// </summary>
    public static long ForDaysOff(int worked) => 10L * worked * (worked + 1) / 2;

    /// <summary>
    /// Returns the points for a person's nights beside their share.
    /// </summary>
    public static long ForNights(FairShare nights) => 5 * nights.WholeDistance;

    /// <summary>
    /// Returns the points for a person's weekend shifts beside their share.
    /// </summary>
    public static long ForWeekendShifts(FairShare weekendShifts) => 4 * weekendShifts.WholeDistance;

    /// <summary>
    /// Returns the points for all of a person's shifts beside their share.
    /// </summary>
    public static long ForAllShifts(FairShare allShifts) => 4 * allShifts.WholeDistance;

    /// <summary>
    /// Returns the points for a number of single days.
    /// </summary>
    public static long ForSingleDays(int singleDays) => 2L * singleDays;
}

/// <summary>
/// The missed wishes of a whole roster, person by person in the order of the case.
/// Fewer points are better, and broken holiday days are counted apart from them.
/// </summary>
public sealed class RosterScore
{
    /// <summary>
    /// Scores a roster made for a case.
    /// </summary>
    public RosterScore(RosterCase rosterCase, DutyRoster roster)
    {
        var weights = new Weights(rosterCase);
        var days = Enumerable.Range(0, rosterCase.Days).ToList();
        var weekend = days.Where(RosterDays.IsWeekend).ToList();
        var totals = Shifts.All.ToDictionary(shift => shift, shift => days.Sum(day => roster.PeopleOn(day, shift).Count));
        var totalWeekend = CountAll(weekend);
        var totalShifts = CountAll(days);

        People =
        [
            .. rosterCase.People.Select(person => new PersonScore(
                person,
                BrokenHoliday: [.. days.Where(day => person.Holiday.Contains(day) && roster.Works(person, day))],
                WorkedDaysOff: [.. days.Where(day => person.DaysOff.Contains(day) && roster.Works(person, day))],
                DayShifts: ShareOn(person, Shift.Day),
                Evenings: ShareOn(person, Shift.Evening),
                Nights: ShareOn(person, Shift.Night),
                WeekendShifts: Share(
                    person, count: weekend.Sum(day => roster.ShiftsOf(person, day).Count), total: totalWeekend),
                AllShifts: Share(person, count: days.Sum(day => roster.ShiftsOf(person, day).Count), total: totalShifts),
                SingleDays: FindSingleDays(rosterCase.Days, day => roster.Works(person, day)))),
        ];

        // Returns how many shifts people work on the days.
        int CountAll(List<int> among) => among.Sum(day => Shifts.All.Sum(shift => roster.PeopleOn(day, shift).Count));

        // Returns how many times a person works one of the three shifts beside their share of the total.
        FairShare ShareOn(Person person, Shift shift) =>
            Share(person, count: days.Count(day => roster.PeopleOn(day, shift).Contains(person)), total: totals[shift]);

        // Returns a person's count of one kind of shift beside their share of the total.
        FairShare Share(Person person, int count, int total) =>
            new(Count: count, Total: total, Weight: weights.Of(person), WeightSum: weights.Sum);
    }

    public IReadOnlyList<PersonScore> People { get; }

    public long Points => People.Sum(person => person.Points);

    public int BrokenHolidayDays => People.Sum(person => person.BrokenHoliday.Count);

    /// <summary>
    /// Returns the days that differ from both the day before and the day after in whether the person works.
    /// The first and the last day have only one neighbor and are never among them.
    /// </summary>
    private static List<int> FindSingleDays(int days, Func<int, bool> works) =>
    [
        .. Enumerable.Range(1, days - 2)
            .Where(day => works(day) != works(day - 1) && works(day) != works(day + 1)),
    ];
}
