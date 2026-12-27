// LengthConverterTests.cs tests the C# length conversion against the shared unit file.

namespace LymMixed.Lengths.Tests;

public class LengthConverterTests
{
    [TestCase(2500, "mm", "m", 2.5)]
    [TestCase(3, "km", "m", 3000)]
    [TestCase(12, "in", "ft", 1)]
    [TestCase(1, "mi", "ft", 5280)]
    public void ConvertsBetweenUnitsOfTheSharedFile(double length, string fromUnit, string toUnit, double expected)
    {
        Assert.That(LengthConverter.Convert(length, fromUnit, toUnit), Is.EqualTo(expected).Within(1e-9));
    }
}
