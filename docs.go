/*
Package splash is SPLASH, a rendering toolkit for emitting formatted output.

[Context]
Work today focuses on terminal rendering (ANSI escapes, palettes, buffered string assembly). Additional render targets may be added later; the public naming uses a `SPLASH_Rendering_*` prefix so new surfaces can sit alongside terminal APIs without collisions.

[Model]
Producers choose a color mode (none, ANSI 16-color, or 24-bit true color), optionally build a numeric-keyed palette mapping each key to distinct open sequences, buffer plain and colored fragments, then call render to obtain the final string. The renderer appends reset after each colored span so interleaving colored and plain segments does not bleed styles.

An optional indentation model sits beside coloring: set a per-level width in spaces, raise or lower a non-negative nesting level, and emit newline boundaries with `SPLASH_Rendering_TerminalRendererBufferLineBreak` so the next text fragment is treated as starting a new line and receives `indentLevel * indentWidth` leading spaces once (for plain and colored buffer calls alike). `SPLASH_Rendering_TerminalRendererRender` and `SPLASH_Rendering_TerminalRendererReset` clear only the string buffer; they do not reset indentation depth unless the caller dedents explicitly.

[Thread Safety]
Surface types used by this package are not safe for concurrent use unless the caller synchronizes access.
*/
package splash
