# SPLASH

SPLASH is a small rendering library. Today it targets **terminals** (ANSI escape sequences, palettes, and a string buffer that applies color and reset correctly). More rendering paths may be added later; public symbols are prefixed with `SPLASH_Rendering_` so new surfaces can grow without renaming the terminal API.

## Concepts

- **Color mode** — `SPLASH_Rendering_TerminalColorModeNone` strips palette escapes (plain text only). `SPLASH_Rendering_TerminalColorModeAnsi16` and `SPLASH_Rendering_TerminalColorModeTrueColor` choose which string from each palette slot is used as the opener before text.
- **Palette** — Integer keys from `0` to `colorAmount-1`. Each key maps to one ANSI-16 opener string and one true-color opener string. Register every key you use; out-of-range keys panic. `Build` freezes the palette for use by one or more renderers.
- **Renderer** — Append plain segments with `SPLASH_Rendering_TerminalRendererBufferContent` and colored segments with `SPLASH_Rendering_TerminalRendererBufferColoredContent`. Colored spans get a reset after the text when the mode is not `None`, so mixed plain and colored output does not leak styles. `SPLASH_Rendering_TerminalRendererRender` returns the full string and clears the buffer.

## Example

```go
const (
	severityError = 0
	severityInfo  = 1
)

builder := splash.SPLASH_Rendering_TerminalPaletteBuilderCreate(2)
builder.Register(severityError, splash.SPLASH_Rendering_TerminalColorAnsi16_Red, splash.SPLASH_Rendering_TerminalTrueColor(231, 76, 60))
builder.Register(severityInfo, splash.SPLASH_Rendering_TerminalColorAnsi16_Cyan, splash.SPLASH_Rendering_TerminalTrueColor(52, 152, 219))
palette := builder.Build()

renderer := splash.SPLASH_Rendering_TerminalRendererCreate(splash.SPLASH_Rendering_TerminalColorModeAnsi16, palette)
splash.SPLASH_Rendering_TerminalRendererBufferColoredContent(renderer, "error:", severityError)
splash.SPLASH_Rendering_TerminalRendererBufferContent(renderer, " disk full\n")
out := splash.SPLASH_Rendering_TerminalRendererRender(renderer)
// use out (e.g. write to os.Stdout)
```

## Helpers

- **Fixed ANSI colors** — `SPLASH_Rendering_TerminalColorAnsi16_*` and `Bright*` constants are ready-made open sequences.
- **Factories** — `SPLASH_Rendering_TerminalANSI16(code)` and `SPLASH_Rendering_TerminalTrueColor(r, g, b)` build openers for palette registration or manual composition (remember to reset with `\033[0m` when not using the renderer’s colored buffer path).

## Tests

Terminal behavior is covered under Shield in `libs/splash/tests` (scenarios for plain render, palette modes, interleaved segments, panic on bad keys, and escape factories).
