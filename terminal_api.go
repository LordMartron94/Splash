package splash

import (
	"fmt"
	"splash/internal"
)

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

type SPLASH_Rendering_TerminalColorMode = internal.TerminalColorMode

const (
	SPLASH_Rendering_TerminalColorModeNone      = internal.TerminalColorMode_None
	SPLASH_Rendering_TerminalColorModeAnsi16    = internal.TerminalColorMode_Ansi16
	SPLASH_Rendering_TerminalColorModeTrueColor = internal.TerminalColorMode_TrueColor
)

type SPLASH_Rendering_TerminalPaletteBuilder = internal.TerminalPaletteBuilder
type SPLASH_Rendering_TerminalPalette = internal.TerminalPalette

func SPLASH_Rendering_TerminalPaletteBuilderCreate(colorAmount int) *SPLASH_Rendering_TerminalPaletteBuilder {
	return internal.TerminalPaletteBuilderCreate(colorAmount)
}

type SPLASH_Rendering_TerminalRenderer = internal.TerminalRenderer

func SPLASH_Rendering_TerminalRendererCreate(colorMode SPLASH_Rendering_TerminalColorMode, palette *SPLASH_Rendering_TerminalPalette) *SPLASH_Rendering_TerminalRenderer {
	return internal.TerminalRendererCreate(colorMode, palette)
}

func SPLASH_Rendering_TerminalRendererBufferContent(renderer *SPLASH_Rendering_TerminalRenderer, content string) {
	internal.TerminalRendererBufferContent(renderer, content)
}

func SPLASH_Rendering_TerminalRendererBufferColoredContent(renderer *SPLASH_Rendering_TerminalRenderer, content string, colorKey int) {
	internal.TerminalRendererBufferColoredContent(renderer, content, colorKey)
}

func SPLASH_Rendering_TerminalRendererReset(renderer *SPLASH_Rendering_TerminalRenderer) {
	internal.TerminalRendererReset(renderer)
}

func SPLASH_Rendering_TerminalRendererRender(renderer *SPLASH_Rendering_TerminalRenderer) string {
	return internal.TerminalRendererRender(renderer)
}

func SPLASH_Rendering_TerminalANSI16(code uint8) string {
	return fmt.Sprintf("\033[%dm", code)
}

func SPLASH_Rendering_TerminalTrueColor(r, g, b uint8) string {
	return fmt.Sprintf("\033[38;2;%d;%d;%dm", r, g, b)
}
