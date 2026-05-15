/*
Package splash is SPLASH, a rendering toolkit for emitting formatted output.

[Context]
Work today focuses on terminal rendering (ANSI escapes, palettes, buffered string assembly). Additional render targets may be added later; the public naming uses a `SPLASH_Rendering_*` prefix so new surfaces can sit alongside terminal APIs without collisions.

[Model]
Producers choose a color mode (none, ANSI 16-color, or 24-bit true color), optionally build a numeric-keyed palette mapping each key to distinct open sequences, buffer plain and colored fragments, then call render to obtain the final string. The renderer appends reset after each colored span so interleaving colored and plain segments does not bleed styles.

[Thread Safety]
Surface types used by this package are not safe for concurrent use unless the caller synchronizes access.
*/
package splash
