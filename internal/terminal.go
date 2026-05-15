package internal

import (
	"fmt"
	"strings"
)

// ------------------------------------------------------------------ COLOR MODE

//go:generate stringer -type TerminalColorMode
type TerminalColorMode uint8

const (
	TerminalColorMode_None TerminalColorMode = iota + 1
	TerminalColorMode_Ansi16
	TerminalColorMode_TrueColor
)

// ------------------------------------------------------------------ COLOR PALETTE

type TerminalPalette struct {
	ansi16    [][]byte
	trueColor [][]byte
}

type TerminalPaletteBuilder struct {
	colorAmount int

	ansi16    [][]byte
	trueColor [][]byte
}

func TerminalPaletteBuilderCreate(colorAmount int) *TerminalPaletteBuilder {
	return &TerminalPaletteBuilder{
		colorAmount: colorAmount,

		ansi16:    make([][]byte, colorAmount),
		trueColor: make([][]byte, colorAmount),
	}
}

/*
Register registers a color configuration for a given color key.

It panics if the given key is outside the range.

Note: this overrides previously registered values on duplicate keys.
*/
func (b *TerminalPaletteBuilder) Register(colorKey int, ansi16 string, trueColor string) {
	if colorKey < 0 || colorKey >= b.colorAmount {
		panic(fmt.Errorf("cannot register key '%d' as it is outside range 0-%d (exclusive)", colorKey, b.colorAmount))
	}

	b.ansi16[colorKey] = []byte(ansi16)
	b.trueColor[colorKey] = []byte(trueColor)
}

/*
Build builds the terminal palette.
*/
func (b *TerminalPaletteBuilder) Build() *TerminalPalette {
	ansi16 := make([][]byte, b.colorAmount)
	trueColor := make([][]byte, b.colorAmount)

	copy(ansi16, b.ansi16)
	copy(trueColor, b.trueColor)

	return &TerminalPalette{
		ansi16:    ansi16,
		trueColor: trueColor,
	}
}

// ------------------------------------------------------------------ RENDERER

const ansiResetTemplate = "\033[0m"

type TerminalRenderer struct {
	buffer      *strings.Builder
	indentWidth int
	indentLevel int

	colorAmount   int
	loadedPalette [][]byte
	ansiReset     []byte

	pendingIndent bool
}

func TerminalRendererCreate(colorMode TerminalColorMode, palette *TerminalPalette) *TerminalRenderer {
	renderer := &TerminalRenderer{
		indentWidth:   0,
		indentLevel:   0,
		buffer:        &strings.Builder{},
		colorAmount:   0,
		loadedPalette: make([][]byte, 0),
		ansiReset:     make([]byte, 0),
		pendingIndent: true,
	}

	if palette == nil {
		return renderer
	}

	maxColors := len(palette.ansi16)

	var loadedPalette [][]byte
	var ansiReset []byte

	switch colorMode {
	case TerminalColorMode_None:
		loadedPalette = make([][]byte, maxColors)
	case TerminalColorMode_Ansi16:
		loadedPalette = palette.ansi16
		ansiReset = []byte(ansiResetTemplate)
	case TerminalColorMode_TrueColor:
		loadedPalette = palette.trueColor
		ansiReset = []byte(ansiResetTemplate)
	default:
		panic(fmt.Errorf("unknown/unsupported color mode: %v", colorMode))
	}

	renderer.colorAmount = maxColors
	renderer.loadedPalette = loadedPalette
	renderer.ansiReset = ansiReset

	return renderer
}

func TerminalRendererSetIndentWidth(renderer *TerminalRenderer, indentWidth int) {
	renderer.indentWidth = indentWidth
}

func TerminalRendererIndent(renderer *TerminalRenderer) {
	renderer.indentLevel++
}

func TerminalRendererDedent(renderer *TerminalRenderer) {
	if renderer.indentLevel == 0 {
		return
	}

	renderer.indentLevel--
}

func TerminalRendererBufferLineBreak(renderer *TerminalRenderer) {
	renderer.buffer.WriteRune('\n')
	renderer.pendingIndent = true
}

func TerminalRendererBufferContent(renderer *TerminalRenderer, content string) {
	terminalRendererHandlerIndent(renderer)
	renderer.buffer.WriteString(content)
}

func TerminalRendererBufferColoredContent(renderer *TerminalRenderer, content string, colorKey int) {
	if colorKey >= renderer.colorAmount || colorKey < 0 {
		panic(fmt.Errorf("cannot use key '%d' as it is outside range 0-%d (exclusive)", colorKey, renderer.colorAmount))
	}

	colorBytes := renderer.loadedPalette[colorKey]

	terminalRendererHandlerIndent(renderer)

	renderer.buffer.Write(colorBytes)
	renderer.buffer.WriteString(content)
	renderer.buffer.Write(renderer.ansiReset)
}

func TerminalRendererReset(renderer *TerminalRenderer) {
	renderer.buffer.Reset()
}

func TerminalRendererRender(renderer *TerminalRenderer) string {
	content := renderer.buffer.String()

	renderer.buffer.Reset()

	return content
}

func terminalRendererHandlerIndent(renderer *TerminalRenderer) {
	if renderer.pendingIndent {
		numberOfSpaces := renderer.indentLevel * renderer.indentWidth

		for i := 0; i < numberOfSpaces; i++ {
			renderer.buffer.WriteRune(' ')
		}

		renderer.pendingIndent = false
	}
}
