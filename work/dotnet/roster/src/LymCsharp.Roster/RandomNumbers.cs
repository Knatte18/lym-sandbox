// RandomNumbers.cs generates random numbers that depend on the seed alone, whatever the runtime.

namespace LymCsharp.Roster;

/// <summary>
/// An endless row of random numbers, the same for the same seed on every machine and runtime.
/// </summary>
internal sealed class RandomNumbers(ulong seed)
{
    private ulong _state = seed;

    /// <summary>
    /// Returns a whole number from 0 up to, but not including, a bound above zero.
    /// </summary>
    public int Below(int bound) => (int)(((Next() >> 32) * (ulong)bound) >> 32);

    /// <summary>
    /// Returns a number from 0 up to, but not including, 1.
    /// </summary>
    public double Fraction() => (Next() >> 11) * (1.0 / (1UL << 53));

    /// <summary>
    /// Returns 64 random bits, by the published SplitMix64 algorithm.
    /// </summary>
    private ulong Next()
    {
        _state += 0x9E3779B97F4A7C15;
        var bits = _state;
        bits = (bits ^ (bits >> 30)) * 0xBF58476D1CE4E5B9;
        bits = (bits ^ (bits >> 27)) * 0x94D049BB133111EB;
        return bits ^ (bits >> 31);
    }
}
