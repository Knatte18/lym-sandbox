// JsonShape.cs finds where a JSON text is not what a file format asks for, and says so in words for the user.

using System.Text;
using System.Text.Json;
using System.Text.Json.Serialization.Metadata;

namespace LymCsharp.Roster;

/// <summary>
/// The check of a JSON text against the shape of a type.
/// The type is built from texts, whole numbers, lists, dictionaries with texts as keys, and records of these.
/// </summary>
internal static class JsonShape
{
    /// <summary>
    /// Returns the first place where a text is not JSON or does not have exactly the shape of the type,
    /// with its line counted from 1 and what is wrong there, or null when there is none.
    /// The options name the keys of the type's records.
    /// </summary>
    public static string? FindFault(string content, Type type, JsonSerializerOptions options)
    {
        if (string.IsNullOrWhiteSpace(content))
        {
            return "the file is empty.";
        }

        var bytes = Encoding.UTF8.GetBytes(content);
        if (FindSyntaxFault(bytes) is { } syntaxFault)
        {
            return syntaxFault;
        }

        var reader = new Utf8JsonReader(bytes);
        reader.Read();
        return FindValueFault(ref reader, type, "the file", options) is { } fault
            ? $"line {LineOf(bytes, fault.Position)}: {fault.Problem}."
            : null;
    }

    /// <summary>
    /// Returns where a text stops being JSON and what to look for there, or null when all of it is JSON.
    /// </summary>
    private static string? FindSyntaxFault(byte[] bytes)
    {
        if (FindSyntaxBreak(bytes, allowTrailingCommas: false) is not { } place)
        {
            return null;
        }

        var isTrailingComma = FindSyntaxBreak(bytes, allowTrailingCommas: true) != place;
        var problem = isTrailingComma
            ? "there is a comma too many before the closing bracket"
            : "the JSON is broken here or just before; "
              + "look for a comma, colon, quote or bracket that is missing or one too many";
        return $"line {place.Line + 1}, character {place.Character + 1}: {problem}.";
    }

    /// <summary>
    /// Returns the line and the character in it, both counted from 0, at which a text stops being JSON,
    /// or null when all of it is JSON.
    /// </summary>
    private static (long Line, int Character)? FindSyntaxBreak(byte[] bytes, bool allowTrailingCommas)
    {
        var reader = new Utf8JsonReader(bytes, new JsonReaderOptions { AllowTrailingCommas = allowTrailingCommas });
        try
        {
            while (reader.Read())
            {
            }

            return null;
        }
        catch (JsonException problem)
        {
            var line = problem.LineNumber ?? 0;
            var lineStart = 0;
            for (var passed = 0; passed < line; passed++)
            {
                lineStart = Array.IndexOf(bytes, (byte)'\n', lineStart) + 1;
            }

            var length = Math.Min((int)(problem.BytePositionInLine ?? 0), bytes.Length - lineStart);
            return (line, Encoding.UTF8.GetCharCount(bytes, lineStart, length));
        }
    }

    /// <summary>
    /// Returns the first fault in the value the reader stands on, or null and the reader at the value's end.
    /// The value is named in the fault as given, such as "the file".
    /// </summary>
    private static Fault? FindValueFault(ref Utf8JsonReader reader, Type type, string name, JsonSerializerOptions options)
    {
        if (reader.TokenType == JsonTokenType.Null)
        {
            return new Fault(reader.TokenStartIndex, $"{name} is null; give it a value");
        }

        if (type == typeof(string))
        {
            return reader.TokenType != JsonTokenType.String
                ? new Fault(reader.TokenStartIndex, $"{name} must be a text in quotes")
                : TextOf(ref reader) is null ? BadCode(reader.TokenStartIndex) : null;
        }

        if (type == typeof(int) || type == typeof(long))
        {
            return FindNumberFault(ref reader, type, name);
        }

        var kind = options.GetTypeInfo(type).Kind;
        var isList = kind == JsonTypeInfoKind.Enumerable;
        if (reader.TokenType != (isList ? JsonTokenType.StartArray : JsonTokenType.StartObject))
        {
            return new Fault(reader.TokenStartIndex, $"{name} must be {(isList ? "a list in [ ]" : "keys and values in { }")}");
        }

        return isList ? FindListFault(ref reader, type.GetGenericArguments()[0], name, options)
            : FindObjectFault(ref reader, type, name, options);
    }

    /// <summary>
    /// Returns what keeps the value the reader stands on from being a whole number of the type, or null.
    /// </summary>
    private static Fault? FindNumberFault(ref Utf8JsonReader reader, Type type, string name)
    {
        if (reader.TokenType != JsonTokenType.Number)
        {
            return new Fault(reader.TokenStartIndex, $"{name} must be a whole number, without quotes");
        }

        if (type == typeof(int) ? reader.TryGetInt32(out _) : reader.TryGetInt64(out _))
        {
            return null;
        }

        var number = Encoding.UTF8.GetString(reader.ValueSpan);
        var problem = number.AsSpan().ContainsAny(".eE") ? "and must be a whole number, written in digits only"
            : number.StartsWith('-') ? "which is too small"
            : "which is too large";
        return new Fault(reader.TokenStartIndex, $"{name} is {number}, {problem}");
    }

    /// <summary>
    /// Returns the first fault in the list the reader stands at the start of, or null and the reader at its end.
    /// </summary>
    private static Fault? FindListFault(ref Utf8JsonReader reader, Type entryType, string name, JsonSerializerOptions options)
    {
        while (reader.Read() && reader.TokenType != JsonTokenType.EndArray)
        {
            if (FindValueFault(ref reader, entryType, $"an entry of {name}", options) is { } fault)
            {
                return fault;
            }
        }

        return null;
    }

    /// <summary>
    /// Returns the first fault in the record or dictionary the reader stands at the start of,
    /// or null and the reader at its end.
    /// </summary>
    private static Fault? FindObjectFault(ref Utf8JsonReader reader, Type type, string name, JsonSerializerOptions options)
    {
        var info = options.GetTypeInfo(type);
        var isDictionary = info.Kind == JsonTypeInfoKind.Dictionary;
        var start = reader.TokenStartIndex;
        var seen = new HashSet<string>();
        while (reader.Read() && reader.TokenType != JsonTokenType.EndObject)
        {
            var position = reader.TokenStartIndex;
            if (TextOf(ref reader) is not { } key)
            {
                return BadCode(position);
            }

            var property = info.Properties.FirstOrDefault(property => property.Name == key);
            if (property is null && !isDictionary)
            {
                return new Fault(position, $"the key {VisibleText.Quote(key)} is unknown; {SuggestKey(info, key)}");
            }

            if (!seen.Add(key))
            {
                return new Fault(position, $"the key {VisibleText.Quote(key)} stands twice in {name}");
            }

            reader.Read();
            if (reader.TokenType == JsonTokenType.Null && property?.AssociatedParameter is { HasDefaultValue: true })
            {
                return new Fault(reader.TokenStartIndex, $"{VisibleText.Quote(key)} is null; leave it out or give it a value");
            }

            var valueType = property?.PropertyType ?? type.GetGenericArguments()[1];
            if (FindValueFault(ref reader, valueType, VisibleText.Quote(key), options) is { } fault)
            {
                return fault;
            }
        }

        var missing = info.Properties.FirstOrDefault(
            property => property.AssociatedParameter is { HasDefaultValue: false } && !seen.Contains(property.Name));
        return missing is null ? null : new Fault(start, $"{name} lacks the key \"{missing.Name}\"");
    }

    /// <summary>
    /// Returns which key to write in place of one a record does not have.
    /// </summary>
    private static string SuggestKey(JsonTypeInfo record, string key)
    {
        var names = record.Properties.Select(property => property.Name).ToList();
        var sameLetters = names.FirstOrDefault(name => name.Equals(key, StringComparison.OrdinalIgnoreCase));
        return sameLetters is null
            ? "the keys here are " + string.Join(", ", names.Select(VisibleText.Quote))
            : $"write \"{sameLetters}\"";
    }

    /// <summary>
    /// Returns the text or key the reader stands on, or null when it holds a code that stands for no character.
    /// </summary>
    private static string? TextOf(ref Utf8JsonReader reader)
    {
        try
        {
            return reader.GetString();
        }
        catch (InvalidOperationException)
        {
            return null;
        }
    }

    /// <summary>
    /// Returns the fault of a text that holds a code for no character.
    /// </summary>
    private static Fault BadCode(long position) =>
        new(position, "the text holds a \\u code that stands for no character");

    /// <summary>
    /// Returns the line, counted from 1, in which a position of a text stands.
    /// </summary>
    private static int LineOf(byte[] bytes, long position) => 1 + bytes.AsSpan(0, (int)position).Count((byte)'\n');

    /// <summary>
    /// What is wrong at a position of a text.
    /// </summary>
    private readonly record struct Fault(long Position, string Problem);
}
