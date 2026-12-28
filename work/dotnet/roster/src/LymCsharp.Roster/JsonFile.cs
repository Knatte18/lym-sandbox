// JsonFile.cs reads the JSON files the user names and reports what is wrong with them.

using System.Text;
using System.Text.Json;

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
    };

    /// <summary>
    /// Reads a file whose content has exactly the shape of the type, with no null anywhere.
    /// </summary>
    public static T Read<T>(string path)
    {
        try
        {
            var content = File.ReadAllText(path);
            RejectNull(content);
            return JsonSerializer.Deserialize<T>(content, Options)!;
        }
        catch (Exception problem) when (IsFileProblem(problem) || problem is JsonException)
        {
            throw new RosterFileException(path, problem.Message, problem);
        }
    }

    /// <summary>
    /// Reports whether an exception says that a path cannot be used, rather than that the program is wrong.
    /// </summary>
    public static bool IsFileProblem(Exception problem) =>
        problem is IOException or UnauthorizedAccessException or ArgumentException;

    /// <summary>
    /// Checks that a JSON text holds no null anywhere.
    /// </summary>
    private static void RejectNull(string content)
    {
        var reader = new Utf8JsonReader(Encoding.UTF8.GetBytes(content));
        while (reader.Read())
        {
            if (reader.TokenType == JsonTokenType.Null)
            {
                throw new JsonException("null is not a value here; leave the entry out instead.");
            }
        }
    }
}
