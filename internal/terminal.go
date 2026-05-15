package internal

import "strings"

type TerminalColorMode uint8

const (
	TerminalColorMode_None TerminalColorMode = iota + 1
	TerminalColorMode_Ansi16
	TerminalColorMode_TrueColor
)

type TerminalRenderer struct {
	buffer *strings.Builder
}

func TerminalRendererCreate(colorMode TerminalColorMode) *TerminalRenderer {
	return &TerminalRenderer{
		buffer: &strings.Builder{},
	}
}

func TerminalRendererBufferContent(renderer *TerminalRenderer, content string) {
	renderer.buffer.WriteString(content)
}

func TerminalRendererRender(renderer *TerminalRenderer) string {
	return renderer.buffer.String()
}
