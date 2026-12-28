// FairShare.cs works out how much of the work is each person's fair share, in whole numbers only.

namespace LymCsharp.Roster;

/// <summary>
/// How much of the work each person of a case should carry, relative to the others.
/// </summary>
public sealed class Weights
{
    private readonly Dictionary<Person, long> _weights;

    /// <summary>
    /// Weighs the people of a case by their contract and the days they are neither absent nor wish to be on holiday.
    /// </summary>
    public Weights(RosterCase rosterCase)
    {
        _weights = rosterCase.People.ToDictionary(
            person => person,
            person => (long)person.ShiftsPerWeek * (rosterCase.Days - person.Holiday.Count - person.Absent.Count));
        if (_weights.Values.All(weight => weight == 0))
        {
            _weights = rosterCase.People.ToDictionary(person => person, person => (long)person.ShiftsPerWeek);
        }

        Sum = _weights.Values.Sum();
    }

    /// <summary>
    /// The weights of all people together, which is above zero.
    /// </summary>
    public long Sum { get; }

    /// <summary>
    /// Returns the weight of a person of the case, which means something only beside the weights of the others.
    /// </summary>
    public long Of(Person person) => _weights[person];
}

/// <summary>
/// How many shifts of one kind a person has, beside their share of all shifts of that kind.
/// The share is the total times the weight, divided by the sum of all weights.
/// </summary>
public sealed record FairShare(long Count, long Total, long Weight, long WeightSum)
{
    /// <summary>
    /// The distance between the count and the exact share, rounded down to a whole number.
    /// </summary>
    public long WholeDistance => Math.Abs(Count * WeightSum - Total * Weight) / WeightSum;

    /// <summary>
    /// Whether the count is below the exact share.
    /// </summary>
    public bool IsBelowShare => Count * WeightSum < Total * Weight;

    /// <summary>
    /// The share with two decimals, such as "4.67".
    /// </summary>
    public string ShareText
    {
        get
        {
            var hundredths = (200 * Total * Weight + WeightSum) / (2 * WeightSum);
            return $"{hundredths / 100}.{hundredths % 100:00}";
        }
    }
}
