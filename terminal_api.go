package splash

import (
	"fmt"
	"splash/internal"
)

/*
SPLASH_Rendering_TerminalColorAnsi16_* and SPLASH_Rendering_TerminalColorAnsi16_Bright* are literal CSI sequences that open ANSI 16-color foreground (SGR).

[Context]
Each constant is a full escape sequence (for example `\033[31m` for red). They do not include a trailing reset; use `SPLASH_Rendering_TerminalRendererBufferColoredContent` (which resets after the span), append `\033[0m`, or rely on palette entries you control.

[Examples]
Concatenate `SPLASH_Rendering_TerminalColorAnsi16_Red` before text and `\033[0m` after when hand-building strings outside the renderer.
*/
const (
	SPLASH_Rendering_TerminalColorAnsi16_Black   = "\033[30m"
	SPLASH_Rendering_TerminalColorAnsi16_Red     = "\033[31m"
	SPLASH_Rendering_TerminalColorAnsi16_Green   = "\033[32m"
	SPLASH_Rendering_TerminalColorAnsi16_Yellow  = "\033[33m"
	SPLASH_Rendering_TerminalColorAnsi16_Blue    = "\033[34m"
	SPLASH_Rendering_TerminalColorAnsi16_Magenta = "\033[35m"
	SPLASH_Rendering_TerminalColorAnsi16_Cyan    = "\033[36m"
	SPLASH_Rendering_TerminalColorAnsi16_White   = "\033[37m"

	SPLASH_Rendering_TerminalColorAnsi16_BrightBlack   = "\033[90m"
	SPLASH_Rendering_TerminalColorAnsi16_BrightRed     = "\033[91m"
	SPLASH_Rendering_TerminalColorAnsi16_BrightGreen   = "\033[92m"
	SPLASH_Rendering_TerminalColorAnsi16_BrightYellow  = "\033[93m"
	SPLASH_Rendering_TerminalColorAnsi16_BrightBlue    = "\033[94m"
	SPLASH_Rendering_TerminalColorAnsi16_BrightMagenta = "\033[95m"
	SPLASH_Rendering_TerminalColorAnsi16_BrightCyan    = "\033[96m"
	SPLASH_Rendering_TerminalColorAnsi16_BrightWhite   = "\033[97m"
)

/*
SPLASH_Rendering_TerminalColorMode selects how colored output is encoded when buffering with a palette.

[Context]
`SPLASH_Rendering_TerminalColorModeNone` suppresses palette bytes (plain text only, even for `SPLASH_Rendering_TerminalRendererBufferColoredContent`). `SPLASH_Rendering_TerminalColorModeAnsi16` and `SPLASH_Rendering_TerminalColorModeTrueColor` select which column of each palette entry the renderer emits.
*/
type SPLASH_Rendering_TerminalColorMode = internal.TerminalColorMode

const (
	SPLASH_Rendering_TerminalColorModeNone      = internal.TerminalColorMode_None
	SPLASH_Rendering_TerminalColorModeAnsi16    = internal.TerminalColorMode_Ansi16
	SPLASH_Rendering_TerminalColorModeTrueColor = internal.TerminalColorMode_TrueColor
)

/*
SPLASH_Rendering_TerminalPaletteBuilder accumulates ANSI 16 and true-color open sequences keyed by integers in `[0, colorAmount)`.

[Context]
Call `Register` per key with the exact byte strings you want prefixed before text (typically from `SPLASH_Rendering_TerminalANSI16`, `SPLASH_Rendering_TerminalTrueColor`, or the predefined `SPLASH_Rendering_TerminalColorAnsi16_*` constants), then `Build` to freeze an immutable palette for the renderer.

[Panics]
`Register` panics when `colorKey` is out of range. Re-registering a key replaces the prior entry.

[Side Effects]
Mutates the builder until `Build`; the built palette is safe to share with multiple renderers.
*/
type SPLASH_Rendering_TerminalPaletteBuilder = internal.TerminalPaletteBuilder

/*
SPLASH_Rendering_TerminalPalette is the immutable palette produced by `SPLASH_Rendering_TerminalPaletteBuilder.Build`.
*/
type SPLASH_Rendering_TerminalPalette = internal.TerminalPalette

/*
SPLASH_Rendering_TerminalPaletteBuilderCreate constructs a palette builder for `colorAmount` distinct keys.

[Parameters]
`colorAmount` must cover every `colorKey` you will pass to `SPLASH_Rendering_TerminalRendererBufferColoredContent` (keys are `0 .. colorAmount-1`). Unregistered keys behave as empty prefixes in modes that apply color; register every used key explicitly.

[Returns]
Returns a new builder with empty slots for both ANSI 16 and true-color columns.

[Side Effects]
Allocates backing storage proportional to `colorAmount`.
*/
func SPLASH_Rendering_TerminalPaletteBuilderCreate(colorAmount int) *SPLASH_Rendering_TerminalPaletteBuilder {
	return internal.TerminalPaletteBuilderCreate(colorAmount)
}

/*
SPLASH_Rendering_TerminalRenderer buffers terminal output as a growable string.

[Context]
Create with `SPLASH_Rendering_TerminalRendererCreate`, configure optional indentation with `SPLASH_Rendering_TerminalRendererSetIndentWidth` and `SPLASH_Rendering_TerminalRendererIndent` / `SPLASH_Rendering_TerminalRendererDedent`, append with `SPLASH_Rendering_TerminalRendererBufferContent` / `SPLASH_Rendering_TerminalRendererBufferColoredContent`, use line boundaries with `SPLASH_Rendering_TerminalRendererBufferLineBreak` when building multi-line output, then `SPLASH_Rendering_TerminalRendererRender` to take the full string and clear the internal buffer. Use `SPLASH_Rendering_TerminalRendererReset` to discard buffered content without producing a string.

[Thread Safety]
Not safe for concurrent use without external locking.
*/
type SPLASH_Rendering_TerminalRenderer = internal.TerminalRenderer

/*
SPLASH_Rendering_TerminalRendererCreate constructs a renderer for the given mode and palette.

[Parameters]
Pass `palette` nil for a color-capacity-zero renderer suitable for plain `SPLASH_Rendering_TerminalRendererBufferContent` only; `SPLASH_Rendering_TerminalRendererBufferColoredContent` will panic if the palette cannot satisfy the key.

[Context]
When `colorMode` is `SPLASH_Rendering_TerminalColorModeNone`, colored buffer calls emit only the text body (palette openers and resets are suppressed) so output stays free of escapes. When mode is ANSI 16 or true color, colored calls emit open sequence, text, then `\033[0m`.

[Panics]
Panics when `colorMode` is not a known constant.

[Side Effects]
Allocates the internal buffer and references palette slices without copying the palette contents after creation; treat the palette as read-only once passed in.
*/
func SPLASH_Rendering_TerminalRendererCreate(colorMode SPLASH_Rendering_TerminalColorMode, palette *SPLASH_Rendering_TerminalPalette) *SPLASH_Rendering_TerminalRenderer {
	return internal.TerminalRendererCreate(colorMode, palette)
}

/*
SPLASH_Rendering_TerminalRendererSetIndentWidth sets how many space characters one indentation level contributes.

[Context]
Emitted indentation is `indentLevel * indentWidth` spaces whenever a new line is started (after `SPLASH_Rendering_TerminalRendererBufferLineBreak` or at the very first buffered output). The default width is zero until set.

[Side Effects]
Mutates `renderer`'s indentation configuration.
*/
func SPLASH_Rendering_TerminalRendererSetIndentWidth(renderer *SPLASH_Rendering_TerminalRenderer, indentWidth int) {
	internal.TerminalRendererSetIndentWidth(renderer, indentWidth)
}

/*
SPLASH_Rendering_TerminalRendererIndent increases the indentation nesting depth by one.

[Side Effects]
Mutates `renderer`'s indent level only; does not write to the buffer.
*/
func SPLASH_Rendering_TerminalRendererIndent(renderer *SPLASH_Rendering_TerminalRenderer) {
	internal.TerminalRendererIndent(renderer)
}

/*
SPLASH_Rendering_TerminalRendererDedent decreases the indentation nesting depth by one.

[Context]
If the level is already zero, this is a no-op so the depth never becomes negative.

[Side Effects]
Mutates `renderer`'s indent level when above zero.
*/
func SPLASH_Rendering_TerminalRendererDedent(renderer *SPLASH_Rendering_TerminalRenderer) {
	internal.TerminalRendererDedent(renderer)
}

/*
SPLASH_Rendering_TerminalRendererBufferLineBreak appends a newline and marks the next buffered text as starting a new line.

[Context]
After a line break, the next `SPLASH_Rendering_TerminalRendererBufferContent` or `SPLASH_Rendering_TerminalRendererBufferColoredContent` prefixes `indentLevel * indentWidth` spaces before its payload. Chaining multiple `BufferContent` calls without an intervening line break keeps later fragments on the same logical line without repeating the indent prefix.

[Side Effects]
Mutates `renderer`'s internal buffer and line-start state.
*/
func SPLASH_Rendering_TerminalRendererBufferLineBreak(renderer *SPLASH_Rendering_TerminalRenderer) {
	internal.TerminalRendererBufferLineBreak(renderer)
}

/*
SPLASH_Rendering_TerminalRendererBufferContent appends unstyled `content` to the renderer buffer.

[Side Effects]
Mutates `renderer`'s internal buffer.
*/
func SPLASH_Rendering_TerminalRendererBufferContent(renderer *SPLASH_Rendering_TerminalRenderer, content string) {
	internal.TerminalRendererBufferContent(renderer, content)
}

/*
SPLASH_Rendering_TerminalRendererBufferColoredContent appends `content` prefixed by the palette entry for `colorKey` and suffixed by reset when the mode applies color.

[Context]
Under `SPLASH_Rendering_TerminalColorModeNone`, no open or reset bytes are written; the effect is the same as `SPLASH_Rendering_TerminalRendererBufferContent` for the text body.

Line-start indentation, when pending, is applied before the palette open sequence so colored lines still align visually with plain lines at the same depth.

[Panics]
Panics when `colorKey` is outside `[0, colorAmount)` for this renderer's palette, or when the internal color mode is invalid.

[Side Effects]
Mutates `renderer`'s internal buffer.
*/
func SPLASH_Rendering_TerminalRendererBufferColoredContent(renderer *SPLASH_Rendering_TerminalRenderer, content string, colorKey int) {
	internal.TerminalRendererBufferColoredContent(renderer, content, colorKey)
}

/*
SPLASH_Rendering_TerminalRendererReset clears buffered content without returning it.

[Context]
Indent depth, indent width, and the “pending line start” flag are preserved; only accumulated string data is discarded.

[Side Effects]
Mutates `renderer`'s internal buffer only.
*/
func SPLASH_Rendering_TerminalRendererReset(renderer *SPLASH_Rendering_TerminalRenderer) {
	internal.TerminalRendererReset(renderer)
}

/*
SPLASH_Rendering_TerminalRendererRender returns the concatenation of all buffered segments and clears the buffer.

[Returns]
Returns the full rendered string. The next buffer operation starts from empty.

[Context]
Indentation depth, width, and line-start state are preserved across render; only the accumulated output string is taken and cleared.

[Side Effects]
Resets `renderer`'s internal buffer after copying its previous contents into the result.
*/
func SPLASH_Rendering_TerminalRendererRender(renderer *SPLASH_Rendering_TerminalRenderer) string {
	return internal.TerminalRendererRender(renderer)
}

/*
SPLASH_Rendering_TerminalANSI16 builds a CSI SGR sequence `\033[<code>m` for the given ANSI SGR parameter.

[Parameters]
Typical foreground colors use codes `30`-`37` and `90`-`97`; behavior is purely formatting and does not validate `code`.

[Returns]
Returns a new string each call.

[Side Effects]
Pure function. No side effects.
*/
func SPLASH_Rendering_TerminalANSI16(code uint8) string {
	return fmt.Sprintf("\033[%dm", code)
}

/*
SPLASH_Rendering_TerminalTrueColor builds a CSI foreground true-color sequence `\\033[38;2;r;g;bm`.

[Returns]
Returns a new string each call.

[Side Effects]
Pure function. No side effects.
*/
func SPLASH_Rendering_TerminalTrueColor(r, g, b uint8) string {
	return fmt.Sprintf("\033[38;2;%d;%d;%dm", r, g, b)
}
