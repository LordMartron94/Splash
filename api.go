package splash

import "splash/internal"

type SPLASH_Rendering_TerminalColorMode = internal.TerminalColorMode

const (
	SPLASH_Rendering_TerminalColorModeNone      = internal.TerminalColorMode_None
	SPLASH_Rendering_TerminalColorModeAnsi16    = internal.TerminalColorMode_Ansi16
	SPLASH_Rendering_TerminalColorModeTrueColor = internal.TerminalColorMode_TrueColor
)

type SPLASH_Rendering_TerminalRenderer = internal.TerminalRenderer

func SPLASH_Rendering_TerminalRendererCreate(colorMode SPLASH_Rendering_TerminalColorMode) *SPLASH_Rendering_TerminalRenderer {
	return internal.TerminalRendererCreate(colorMode)
}

func SPLASH_Rendering_TerminalRendererBufferContent(renderer *SPLASH_Rendering_TerminalRenderer, content string) {
	internal.TerminalRendererBufferContent(renderer, content)
}

func SPLASH_Rendering_TerminalRendererRender(renderer *SPLASH_Rendering_TerminalRenderer) string {
	return internal.TerminalRendererRender(renderer)
}
