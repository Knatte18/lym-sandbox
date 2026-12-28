// VisibleText.cs tells how a text looks on the screen: how wide it is, what of it cannot be seen, and how to quote it.

using System.Globalization;
using System.Text;

namespace LymCsharp.Roster;

/// <summary>
/// The look of texts that come from the user's files.
/// </summary>
internal static class VisibleText
{
    private const int ZeroWidthNonJoiner = 0x200C;
    private const int ZeroWidthJoiner = 0x200D;
    private const int CombiningGraphemeJoiner = 0x034F;

    // The signs that only choose the shape of the sign before them.
    private static readonly (int First, int Last)[] VariationSelectors =
        [(0x180B, 0x180D), (0x180F, 0x180F), (0xFE00, 0xFE0F), (0xE0100, 0xE01EF)];

    // Letters and signs that Unicode does not count as space, but that show nothing.
    private static readonly int[] BlankSigns = [0x115F, 0x2800, 0x3164, 0xFFA0];

    // The signs that take two places, as Unicode's EastAsianWidth.txt lists them.
    // Blocks of pictures stand here whole, though a few signs in them take one place.
    private static readonly (int First, int Last)[] WideSigns =
    [
        (0x1100, 0x115F), (0x231A, 0x231B), (0x2329, 0x232A), (0x23E9, 0x23EC), (0x23F0, 0x23F0), (0x23F3, 0x23F3),
        (0x25FD, 0x25FE), (0x2614, 0x2615), (0x2648, 0x2653), (0x267F, 0x267F), (0x2693, 0x2693), (0x26A1, 0x26A1),
        (0x26AA, 0x26AB), (0x26BD, 0x26BE), (0x26C4, 0x26C5), (0x26CE, 0x26CE), (0x26D4, 0x26D4), (0x26EA, 0x26EA),
        (0x26F2, 0x26F3), (0x26F5, 0x26F5), (0x26FA, 0x26FA), (0x26FD, 0x26FD), (0x2705, 0x2705), (0x270A, 0x270B),
        (0x2728, 0x2728), (0x274C, 0x274C), (0x274E, 0x274E), (0x2753, 0x2755), (0x2757, 0x2757), (0x2795, 0x2797),
        (0x27B0, 0x27B0), (0x27BF, 0x27BF), (0x2B1B, 0x2B1C), (0x2B50, 0x2B50), (0x2B55, 0x2B55), (0x2E80, 0x303E),
        (0x3041, 0x4DBF), (0x4E00, 0xA4CF), (0xA960, 0xA97F), (0xAC00, 0xD7A3), (0xF900, 0xFAFF), (0xFE10, 0xFE19),
        (0xFE30, 0xFE6F), (0xFF01, 0xFF60), (0xFFE0, 0xFFE6), (0x16FE0, 0x1B2FF), (0x1F004, 0x1F004),
        (0x1F0CF, 0x1F0CF), (0x1F18E, 0x1F18E), (0x1F191, 0x1F19A), (0x1F200, 0x1F64F), (0x1F680, 0x1F6FF),
        (0x1F7E0, 0x1F7F0), (0x1F900, 0x1F9FF), (0x1FA70, 0x1FAFF), (0x20000, 0x3FFFD),
    ];

    /// <summary>
    /// Returns what makes a text unfit to be shown as a name, as the end of a sentence about it,
    /// or null when it is fit: it shows something, has no space at either end and holds no hidden character
    /// and none that the program's version of Unicode leaves without a meaning.
    /// The two invisible joiners that some scripts need between letters are not hidden characters here.
    /// </summary>
    public static string? FindFault(string text)
    {
        var signs = text.EnumerateRunes().ToList();
        if (signs.Any(sign => Rune.GetUnicodeCategory(sign) == UnicodeCategory.OtherNotAssigned))
        {
            return "holds a character that the program does not know";
        }

        if (signs.All(sign => IsHidden(sign) || IsBlank(sign) || WidthOf(sign) == 0))
        {
            return "shows nothing on the screen";
        }

        if (signs.Any(IsHidden))
        {
            return "holds a line break or another character that cannot be seen";
        }

        var shown = signs.Where(sign => !NeverShows(sign)).ToList();
        return IsBlank(shown[0]) || IsBlank(shown[^1]) ? "has a space at the start or the end" : null;
    }

    /// <summary>
    /// Returns a text that is equal for two texts exactly when they differ at most in the shape of their spaces,
    /// in how their characters are composed and in characters that show nothing of their own,
    /// among them those that only pick a variant of the character before them.
    /// </summary>
    public static string LookOf(string text)
    {
        // A sign that never shows can keep two others from composing, so it goes before they are normalized.
        var shown = string.Concat(text.EnumerateRunes().Where(sign => !NeverShows(sign)));
        return string.Concat(shown.Normalize().EnumerateRunes().Select(sign => IsBlank(sign) ? " " : sign.ToString()));
    }

    /// <summary>
    /// Returns a text in quotes on one line, with each character that cannot be seen as its code, such as "\u200B".
    /// </summary>
    public static string Quote(string text) => $"\"{string.Concat(text.EnumerateRunes().Select(Show))}\"";

    /// <summary>
    /// Returns how many places a text without line breaks takes on the screen.
    /// </summary>
    public static int WidthOf(string text) => text.EnumerateRunes().Sum(WidthOf);

    /// <summary>
    /// Returns a text with space after it, so that it takes at least a number of places on the screen.
    /// </summary>
    public static string PadRight(string text, int width) => text + new string(' ', Math.Max(0, width - WidthOf(text)));

    /// <summary>
    /// Returns a character as a quoted text shows it.
    /// </summary>
    private static string Show(Rune sign) => sign.Value switch
    {
        '\n' => "\\n",
        '\r' => "\\r",
        '\t' => "\\t",
        _ => IsHidden(sign) || NeverShows(sign) ? CodeOf(sign) : sign.ToString(),
    };

    /// <summary>
    /// Returns a character as the codes that JSON writes for it: one of four digits for each UTF-16 unit.
    /// </summary>
    private static string CodeOf(Rune sign) => string.Concat(sign.ToString().Select(unit => $"\\u{(int)unit:X4}"));

    /// <summary>
    /// Returns how many places a character takes on the screen: none, one or two.
    /// </summary>
    private static int WidthOf(Rune sign)
    {
        var takesNoPlace = Rune.GetUnicodeCategory(sign)
                               is UnicodeCategory.NonSpacingMark or UnicodeCategory.EnclosingMark or UnicodeCategory.Format
                           || sign.Value is >= 0x1160 and <= 0x11FF;
        return takesNoPlace ? 0
            : WideSigns.Any(range => sign.Value >= range.First && sign.Value <= range.Last) ? 2
            : 1;
    }

    /// <summary>
    /// Reports whether a character breaks the line or shows nothing and takes no place, and no script needs it in a name,
    /// or has no meaning in the version of Unicode that the program knows.
    /// </summary>
    private static bool IsHidden(Rune sign) => Rune.GetUnicodeCategory(sign) switch
    {
        UnicodeCategory.Control or UnicodeCategory.LineSeparator or UnicodeCategory.ParagraphSeparator => true,
        UnicodeCategory.OtherNotAssigned => true,
        UnicodeCategory.Format => sign.Value is not (ZeroWidthJoiner or ZeroWidthNonJoiner),
        _ => false,
    };

    /// <summary>
    /// Reports whether a character shows nothing of its own wherever it stands in a text.
    /// </summary>
    private static bool NeverShows(Rune sign) =>
        Rune.GetUnicodeCategory(sign) == UnicodeCategory.Format
        || sign.Value == CombiningGraphemeJoiner
        || VariationSelectors.Any(range => sign.Value >= range.First && sign.Value <= range.Last);

    /// <summary>
    /// Reports whether a character shows only empty space.
    /// </summary>
    private static bool IsBlank(Rune sign) => Rune.IsWhiteSpace(sign) || BlankSigns.Contains(sign.Value);
}
