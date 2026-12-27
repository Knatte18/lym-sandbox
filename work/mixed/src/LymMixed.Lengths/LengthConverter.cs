// LengthConverter.cs converts lengths between the units of the shared unit file.

using System.Text.Json;

namespace LymMixed.Lengths;

/// <summary>
/// Conversion between units of length, each named by its case-sensitive symbol, such as "km".
/// </summary>
public static class LengthConverter
{
    private static readonly Dictionary<string, double> MetresPerUnit = LoadMetresPerUnit();

    /// <summary>
    /// Returns a length given in one unit as a number of another unit.
    /// Both symbols must stand in the shared unit file.
    /// </summary>
    public static double Convert(double length, string fromUnit, string toUnit) =>
        length * MetresPerUnit[fromUnit] / MetresPerUnit[toUnit];

    /// <summary>
    /// Returns lengths given in one unit as numbers of another unit, in the order they were given.
    /// Both symbols must stand in the shared unit file.
    /// </summary>
    public static IReadOnlyList<double> ConvertAll(IReadOnlyList<double> lengths, string fromUnit, string toUnit) =>
        [.. lengths.Select(length => Convert(length, fromUnit, toUnit))];

    /// <summary>
    /// Returns how many metres each unit of the shared unit file is, by the unit's symbol.
    /// </summary>
    private static Dictionary<string, double> LoadMetresPerUnit()
    {
        using var stream = typeof(LengthConverter).Assembly.GetManifestResourceStream("metres_per_unit.json")!;
        return JsonSerializer.Deserialize<Dictionary<string, double>>(stream)!;
    }
}
