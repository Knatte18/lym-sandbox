// JsonFile.cs reads the JSON files the user names and reports what is wrong with them.

using System.Text.Json;
using System.Text.Json.Serialization.Metadata;

namespace LymCsharp.Roster;

/// <summary>
/// A file the user named cannot be read, understood or written.
/// The message names the file and what is wrong, in words for the user.
/// </summary>
public sealed class RosterFileException(string path, string problem, Exception? cause = null)
    : Exception($"{path}: {problem}", cause);

/// <summary>
/// Strict reading of JSON files.
/// </summary>
internal static class JsonFile
{
    private static readonly JsonSerializerOptions Options = new(JsonSerializerOptions.Strict)
    {
        PropertyNamingPolicy = JsonNamingPolicy.CamelCase,
        TypeInfoResolver = new DefaultJsonTypeInfoResolver(),
    };

    /// <summary>
    /// Reads a file whose content has exactly the shape of the type, with no null anywhere.
    /// The type is built from texts, whole numbers, lists, dictionaries with texts as keys, and records of these.
    /// </summary>
    public static T Read<T>(string path)
    {
        var content = ReadText(path);
        return JsonShape.FindFault(content, typeof(T), Options) is { } fault
            ? throw new RosterFileException(path, fault)
            : JsonSerializer.Deserialize<T>(content, Options)!;
    }

    /// <summary>
    /// Reports whether an exception says that a path cannot be used, rather than that the program is wrong.
    /// </summary>
    public static bool IsFileProblem(Exception problem) =>
        problem is IOException or UnauthorizedAccessException or ArgumentException;

    /// <summary>
    /// Returns the whole text of a file.
    /// </summary>
    private static string ReadText(string path)
    {
        try
        {
            return File.ReadAllText(path);
        }
        catch (Exception problem) when (IsFileProblem(problem))
        {
            throw new RosterFileException(path, problem.Message, problem);
        }
    }
}
