// PersonCost.cs works out fast what one person's shifts cost a roster, for a search that asks millions of times.

using System.Numerics;

namespace LymCsharp.Roster;

/// <summary>
/// The days on which one person works each shift: bit 0 of each number stands for the first day of the roster.
/// No day is in more than one of the three.
/// </summary>
internal readonly record struct WorkDays(uint Day, uint Evening, uint Night)
{
    public uint Any => Day | Evening | Night;

    /// <summary>
    /// Returns the days on which the person works one shift.
    /// </summary>
    public uint On(Shift shift) => shift switch
    {
        Shift.Day => Day,
        Shift.Evening => Evening,
        _ => Night,
    };

    /// <summary>
    /// Returns the same days, but with those of another person on the days in the mask.
    /// </summary>
    public WorkDays With(WorkDays other, uint mask) => new(
        (Day & ~mask) | (other.Day & mask),
        (Evening & ~mask) | (other.Evening & mask),
        (Night & ~mask) | (other.Night & mask));
}

/// <summary>
/// What a roster, or a part of one, costs.
/// The costs of the parts add up to that of the whole, and a smaller cost is a better roster:
/// the first number that differs decides, in the order they stand here.
/// Unrest grows with day shifts, evenings and nights away from a person's shares, with uneven weeks,
/// and with changes of shift from one working day to the next.
/// </summary>
internal readonly record struct Cost(int BrokenRules, int HolidayDays, int HolidaySquares, int Points, int Unrest)
    : IComparable<Cost>
{
    public static Cost operator +(Cost one, Cost other) => new(
        one.BrokenRules + other.BrokenRules,
        one.HolidayDays + other.HolidayDays,
        one.HolidaySquares + other.HolidaySquares,
        one.Points + other.Points,
        one.Unrest + other.Unrest);

    public static Cost operator -(Cost one, Cost other) => new(
        one.BrokenRules - other.BrokenRules,
        one.HolidayDays - other.HolidayDays,
        one.HolidaySquares - other.HolidaySquares,
        one.Points - other.Points,
        one.Unrest - other.Unrest);

    public int CompareTo(Cost other) =>
        BrokenRules != other.BrokenRules ? BrokenRules.CompareTo(other.BrokenRules)
        : HolidayDays != other.HolidayDays ? HolidayDays.CompareTo(other.HolidayDays)
        : HolidaySquares != other.HolidaySquares ? HolidaySquares.CompareTo(other.HolidaySquares)
        : Points != other.Points ? Points.CompareTo(other.Points)
        : Unrest.CompareTo(other.Unrest);
}

/// <summary>
/// The cost of any shifts one person of a case may get, in rosters where every shift has the number of people it needs.
/// </summary>
internal sealed class PersonCost
{
    // One night moved to a person further above their share must outweigh a few changes of shift.
    private const int NightUnrestWeight = 2;

    private static readonly (Shift Before, Shift After)[] TooLittleRest =
    [
        .. from before in Shifts.All
           from after in Shifts.All
           where !before.LeavesRestBefore(after)
           select (before, after),
    ];

    private readonly uint _absent;
    private readonly uint _holiday;
    private readonly uint _daysOff;
    private readonly uint _weekend;
    private readonly uint _daysWithTwoNeighbors;
    private readonly uint[] _weeks;
    private readonly int _shiftsPerWeek;
    private readonly int[] _dayOffPoints;
    private readonly int[] _nightPoints;
    private readonly int[] _weekendPoints;
    private readonly int[] _shiftPoints;
    private readonly int[] _dayShiftUnrest;
    private readonly int[] _eveningUnrest;
    private readonly int[] _nightUnrest;

    /// <summary>
    /// Prepares the costs of a person of a case, whose weights are given.
    /// </summary>
    public PersonCost(RosterCase rosterCase, Weights weights, Person person)
    {
        var days = Enumerable.Range(0, rosterCase.Days).ToList();
        _absent = MaskOf(person.Absent);
        _holiday = MaskOf(person.Holiday);
        _daysOff = MaskOf(person.DaysOff);
        _weekend = MaskOf(days.Where(RosterDays.IsWeekend));
        _daysWithTwoNeighbors = MaskOf(days.Skip(1).SkipLast(1));
        _weeks = [.. days.Chunk(RosterDays.PerWeek).Select(MaskOf)];
        _shiftsPerWeek = person.ShiftsPerWeek;
        _dayOffPoints = ByCount(count => WishPoints.ForDaysOff(count));
        _nightPoints = ByCount(count => WishPoints.ForNights(ShareOf(count, PeopleNeededOn(Shift.Night))));
        _weekendPoints = ByCount(
            count => WishPoints.ForWeekendShifts(ShareOf(count, days.Where(RosterDays.IsWeekend).Sum(PeopleNeeded))));
        _shiftPoints = ByCount(count => WishPoints.ForAllShifts(ShareOf(count, days.Sum(PeopleNeeded))));
        _dayShiftUnrest = ByCount(count => UnrestOf(ShareOf(count, PeopleNeededOn(Shift.Day)), weight: 1));
        _eveningUnrest = ByCount(count => UnrestOf(ShareOf(count, PeopleNeededOn(Shift.Evening)), weight: 1));
        _nightUnrest = ByCount(
            count => UnrestOf(ShareOf(count, PeopleNeededOn(Shift.Night)), weight: NightUnrestWeight));

        // Returns the cost of each number of days from none to all of them.
        int[] ByCount(Func<int, long> cost) =>
            [.. Enumerable.Range(0, rosterCase.Days + 1).Select(count => (int)cost(count))];

        // Returns the number of people the shifts of a day need together.
        int PeopleNeeded(int day) => Shifts.All.Sum(shift => rosterCase.NeedOf(day, shift).People);

        // Returns the number of people one shift needs on all days together.
        int PeopleNeededOn(Shift shift) => days.Sum(day => rosterCase.NeedOf(day, shift).People);

        // Returns a count of the person's shifts beside their share of the total.
        FairShare ShareOf(int count, int total) =>
            new(Count: count, Total: total, Weight: weights.Of(person), WeightSum: weights.Sum);
    }

    /// <summary>
    /// Returns what the person's shifts cost.
    /// </summary>
    public Cost Of(WorkDays shifts)
    {
        var works = shifts.Any;
        var brokenHoliday = BitOperations.PopCount(works & _holiday);
        var differsFromDayBefore = works ^ (works << 1);
        var singleDays = differsFromDayBefore & (differsFromDayBefore >> 1) & _daysWithTwoNeighbors;
        var sameShiftAsDayBefore = (shifts.Day & (shifts.Day << 1))
                                   | (shifts.Evening & (shifts.Evening << 1))
                                   | (shifts.Night & (shifts.Night << 1));
        return new Cost(
            BrokenRules: CountBrokenRules(shifts),
            HolidayDays: brokenHoliday,
            HolidaySquares: brokenHoliday * brokenHoliday,
            Points: _dayOffPoints[BitOperations.PopCount(works & _daysOff)]
                    + _nightPoints[BitOperations.PopCount(shifts.Night)]
                    + _weekendPoints[BitOperations.PopCount(works & _weekend)]
                    + _shiftPoints[BitOperations.PopCount(works)]
                    + (int)WishPoints.ForSingleDays(BitOperations.PopCount(singleDays)),
            Unrest: BitOperations.PopCount(works & (works << 1) & ~sameShiftAsDayBefore)
                    + SumSquaredWeeks(works)
                    + _dayShiftUnrest[BitOperations.PopCount(shifts.Day)]
                    + _eveningUnrest[BitOperations.PopCount(shifts.Evening)]
                    + _nightUnrest[BitOperations.PopCount(shifts.Night)]);
    }

    /// <summary>
    /// Returns the unrest of a number of day shifts, evenings or nights beside their share:
    /// the square of the distance between them, times a weight, rounded to a whole number.
    /// Apart from the rounding, the same total distance therefore costs less when many people share it
    /// than when one person has it all.
    /// </summary>
    private static long UnrestOf(FairShare shifts, int weight)
    {
        var distance = shifts.Count * shifts.WeightSum - shifts.Total * shifts.Weight;
        var square = shifts.WeightSum * shifts.WeightSum;
        return (weight * distance * distance + square / 2) / square;
    }

    /// <summary>
    /// Returns the sum of the squared numbers of working days in each week.
    /// The same number of days gives a smaller sum the more evenly the weeks share them.
    /// </summary>
    private int SumSquaredWeeks(uint works)
    {
        var sum = 0;
        foreach (var week in _weeks)
        {
            var days = BitOperations.PopCount(works & week);
            sum += days * days;
        }

        return sum;
    }

    /// <summary>
    /// Returns the days of a set as a mask.
    /// </summary>
    private static uint MaskOf(IEnumerable<int> days) => days.Aggregate(0u, (mask, day) => mask | (1u << day));

    /// <summary>
    /// Returns how many times the person's shifts break a hard rule about one person.
    /// It is 0 exactly when they break none.
    /// </summary>
    private int CountBrokenRules(WorkDays shifts)
    {
        var works = shifts.Any;
        var broken = BitOperations.PopCount(works & _absent);
        foreach (var (before, after) in TooLittleRest)
        {
            broken += BitOperations.PopCount((shifts.On(before) << 1) & shifts.On(after));
        }

        foreach (var week in _weeks)
        {
            broken += Math.Max(0, BitOperations.PopCount(works & week) - _shiftsPerWeek);
        }

        var endsLongRun = works;
        for (var back = 1; back <= HardRules.MostDaysInARow; back++)
        {
            endsLongRun &= works << back;
        }

        return broken + BitOperations.PopCount(endsLongRun);
    }
}
