// ReferenceFile.cs reads the file that lists the comparison cases and the simple method's points on them.

namespace LymCsharp.Roster;

/// <summary>
/// The reference file format.
/// </summary>
public static class ReferenceFile
{
    /// <summary>
    /// The name of the reference file in a directory of cases.
    /// </summary>
    public const string Name = "reference.json";

    /// <summary>
    /// Returns the name of each comparison case, at least one, with the points the simple method must get on it,
    /// in the order of the file.
    /// </summary>
    public static IReadOnlyList<KeyValuePair<string, long>> Read(string path)
    {
        var points = JsonFile.Read<ReferenceContent>(path).SimplePoints;
        return points.Count > 0 ? [.. points] : throw new RosterFileException(path, "\"simplePoints\" names no case.");
    }

    /// <summary>
    /// The content of a reference file: the simple method's points under the name of each case.
    /// </summary>
    private sealed record ReferenceContent(Dictionary<string, long> SimplePoints);
}
