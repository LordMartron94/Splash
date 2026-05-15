package tests

import (
	"fmt"
	"shield"
	"splash"
)

var standardRunCfg = shield.SHIELD_Testing_ScenarioRunConfig{MaxIterations: 1}

func init() {
	cmdOperation := shield.SHIELD_Testing_OperationCreateStateless(
		"operation_splash_terminal",
		"validates the terminal-related behaviours packed inside SPLASH",
		func(_ struct{}, execCtx shield.SHIELD_Testing_ExecutionContext) []shield.SHIELD_Testing_ScenarioRunResult {
			return []shield.SHIELD_Testing_ScenarioRunResult{
				runBasicRenderScenario(execCtx),
				runComplexRenderScenario(execCtx),
				runInterleavedRenderScenario(execCtx),
				runPanicBoundaryScenario(execCtx),
				runColorFactoryScenario(execCtx),
				runIndentationLifecycleScenario(execCtx),
			}
		},
		"SPLASH", "Terminal",
	)

	shield.SHIELD_Registry_OperationRegister(cmdOperation)
}

func runBasicRenderScenario(execCtx shield.SHIELD_Testing_ExecutionContext) shield.SHIELD_Testing_ScenarioRunResult {
	type scenarioInput struct {
		testContent string
	}
	type scenarioOutput struct {
		initialRender string
		flushedRender string
	}

	const testContent = "this is some test content"

	scenario := shield.SHIELD_Testing_ScenarioCreate(
		"scenario_basic_render",
		"validates basic splash terminal rendering functionality and buffer flushing",
		[]shield.SHIELD_Testing_Guard[scenarioInput, scenarioOutput]{
			shield.SHIELD_Testing_GuardCreate(
				"guard_colorless_rendering",
				scenarioInput{testContent: testContent},
				shield.SHIELD_Testing_GuardPolicyMustEqual(
					func(actual, expected scenarioOutput) bool {
						return actual.initialRender == expected.initialRender
					},
					func(output scenarioOutput) string {
						return fmt.Sprintf("%q", output.initialRender)
					},
					scenarioOutput{
						initialRender: testContent,
					},
				),
			),
			shield.SHIELD_Testing_GuardCreate(
				"guard_buffer_flush",
				scenarioInput{testContent: testContent},
				shield.SHIELD_Testing_GuardPolicyMustEqual(
					func(actual, expected scenarioOutput) bool {
						return actual.flushedRender == expected.flushedRender
					},
					func(output scenarioOutput) string {
						return fmt.Sprintf("%q", output.flushedRender)
					},
					scenarioOutput{
						flushedRender: "fresh content",
					},
				),
			),
		},
		func(input scenarioInput) (output scenarioOutput, error error) {
			renderer := splash.SPLASH_Rendering_TerminalRendererCreate(splash.SPLASH_Rendering_TerminalColorModeNone, nil)

			splash.SPLASH_Rendering_TerminalRendererBufferContent(renderer, input.testContent)
			first := splash.SPLASH_Rendering_TerminalRendererRender(renderer)

			splash.SPLASH_Rendering_TerminalRendererBufferContent(renderer, "fresh content")
			second := splash.SPLASH_Rendering_TerminalRendererRender(renderer)

			return scenarioOutput{
				initialRender: first,
				flushedRender: second,
			}, nil
		},
	)

	return shield.SHIELD_Testing_OperationRunScenario(
		scenario,
		execCtx,
		standardRunCfg,
	)
}

const (
	intentCritical = iota
	intentMuted
	intentCount
)

func runComplexRenderScenario(execCtx shield.SHIELD_Testing_ExecutionContext) shield.SHIELD_Testing_ScenarioRunResult {
	type scenarioInput struct {
		testContent string
		colorIntent int
		colorMode   splash.SPLASH_Rendering_TerminalColorMode
	}
	type scenarioOutput struct {
		renderedContent string
	}

	const testContent = "system failure"

	scenario := shield.SHIELD_Testing_ScenarioCreate(
		"scenario_complex_render",
		"validates more complex splash terminal rendering functionality",
		[]shield.SHIELD_Testing_Guard[scenarioInput, scenarioOutput]{
			shield.SHIELD_Testing_GuardCreate(
				"guard_critical_rendering",
				scenarioInput{
					testContent: testContent,
					colorIntent: intentCritical,
					colorMode:   splash.SPLASH_Rendering_TerminalColorModeAnsi16,
				},
				shield.SHIELD_Testing_GuardPolicyMustEqual(
					func(actual, expected scenarioOutput) bool {
						return actual.renderedContent == expected.renderedContent
					},
					func(output scenarioOutput) string {
						return fmt.Sprintf("%q", output.renderedContent)
					},
					scenarioOutput{
						renderedContent: "\033[31m" + testContent + "\033[0m",
					},
				),
			),
			shield.SHIELD_Testing_GuardCreate(
				"guard_critical_rendering_colorless",
				scenarioInput{
					testContent: testContent,
					colorIntent: intentCritical,
					colorMode:   splash.SPLASH_Rendering_TerminalColorModeNone,
				},
				shield.SHIELD_Testing_GuardPolicyMustEqual(
					func(actual, expected scenarioOutput) bool {
						return actual.renderedContent == expected.renderedContent
					},
					func(output scenarioOutput) string {
						return fmt.Sprintf("%q", output.renderedContent)
					},
					scenarioOutput{
						renderedContent: testContent,
					},
				),
			),
		},
		func(input scenarioInput) (output scenarioOutput, error error) {
			paletteBuilder := splash.SPLASH_Rendering_TerminalPaletteBuilderCreate(intentCount)
			paletteBuilder.Register(intentCritical, "\033[31m", "\033[38;2;231;76;60m") // key, ansi16, trueColor

			palette := paletteBuilder.Build()

			renderer := splash.SPLASH_Rendering_TerminalRendererCreate(input.colorMode, palette)
			splash.SPLASH_Rendering_TerminalRendererBufferColoredContent(renderer, input.testContent, intentCritical)
			rendered := splash.SPLASH_Rendering_TerminalRendererRender(renderer)

			return scenarioOutput{
				renderedContent: rendered,
			}, nil
		},
	)

	return shield.SHIELD_Testing_OperationRunScenario(
		scenario,
		execCtx,
		standardRunCfg,
	)
}

func runInterleavedRenderScenario(execCtx shield.SHIELD_Testing_ExecutionContext) shield.SHIELD_Testing_ScenarioRunResult {
	type scenarioInput struct {
		colorMode splash.SPLASH_Rendering_TerminalColorMode
	}
	type scenarioOutput struct {
		renderedContent string
	}

	scenario := shield.SHIELD_Testing_ScenarioCreate(
		"scenario_interleaved_render",
		"validates that multiple colored and uncolored buffer calls interleave without bleeding escape sequences",
		[]shield.SHIELD_Testing_Guard[scenarioInput, scenarioOutput]{
			shield.SHIELD_Testing_GuardCreate(
				"guard_interleaved_ansi16",
				scenarioInput{
					colorMode: splash.SPLASH_Rendering_TerminalColorModeAnsi16,
				},
				shield.SHIELD_Testing_GuardPolicyMustEqual(
					func(actual, expected scenarioOutput) bool {
						return actual.renderedContent == expected.renderedContent
					},
					func(output scenarioOutput) string {
						return fmt.Sprintf("%q", output.renderedContent)
					},
					scenarioOutput{
						// Expected: [Red][FAIL][Reset] connection lost [Gray](500ms)[Reset]
						renderedContent: "\033[31m[FAIL]\033[0m connection lost \033[90m(500ms)\033[0m",
					},
				),
			),
			shield.SHIELD_Testing_GuardCreate(
				"guard_interleaved_colorless",
				scenarioInput{
					colorMode: splash.SPLASH_Rendering_TerminalColorModeNone,
				},
				shield.SHIELD_Testing_GuardPolicyMustEqual(
					func(actual, expected scenarioOutput) bool {
						return actual.renderedContent == expected.renderedContent
					},
					func(output scenarioOutput) string {
						return fmt.Sprintf("%q", output.renderedContent)
					},
					scenarioOutput{
						renderedContent: "[FAIL] connection lost (500ms)",
					},
				),
			),
		},
		func(input scenarioInput) (output scenarioOutput, error error) {
			paletteBuilder := splash.SPLASH_Rendering_TerminalPaletteBuilderCreate(intentCount)
			paletteBuilder.Register(intentCritical, "\033[31m", "\033[38;2;231;76;60m") // Red
			paletteBuilder.Register(intentMuted, "\033[90m", "\033[38;2;127;140;141m")  // Gray
			palette := paletteBuilder.Build()

			renderer := splash.SPLASH_Rendering_TerminalRendererCreate(input.colorMode, palette)

			splash.SPLASH_Rendering_TerminalRendererBufferColoredContent(renderer, "[FAIL]", intentCritical)
			splash.SPLASH_Rendering_TerminalRendererBufferContent(renderer, " connection lost ")
			splash.SPLASH_Rendering_TerminalRendererBufferColoredContent(renderer, "(500ms)", intentMuted)

			rendered := splash.SPLASH_Rendering_TerminalRendererRender(renderer)

			return scenarioOutput{
				renderedContent: rendered,
			}, nil
		},
	)

	return shield.SHIELD_Testing_OperationRunScenario(
		scenario,
		execCtx,
		standardRunCfg,
	)
}

func runPanicBoundaryScenario(execCtx shield.SHIELD_Testing_ExecutionContext) shield.SHIELD_Testing_ScenarioRunResult {
	type scenarioInput struct {
		invalidIntent int
	}
	type scenarioOutput struct{}

	scenario := shield.SHIELD_Testing_ScenarioCreate(
		"scenario_terminal_panic_boundary",
		"validates that passing an out-of-bounds color intent triggers a controlled panic",
		[]shield.SHIELD_Testing_Guard[scenarioInput, scenarioOutput]{
			shield.SHIELD_Testing_GuardCreate(
				"guard_must_panic_out_of_bounds",
				scenarioInput{
					invalidIntent: intentCount + 5,
				},
				shield.SHIELD_Testing_GuardPolicyMustPanic[scenarioOutput](),
			),
		},
		func(input scenarioInput) (output scenarioOutput, error error) {
			paletteBuilder := splash.SPLASH_Rendering_TerminalPaletteBuilderCreate(intentCount)
			palette := paletteBuilder.Build()

			renderer := splash.SPLASH_Rendering_TerminalRendererCreate(splash.SPLASH_Rendering_TerminalColorModeAnsi16, palette)

			splash.SPLASH_Rendering_TerminalRendererBufferColoredContent(renderer, "this should never render", input.invalidIntent)

			return scenarioOutput{}, nil
		},
	)

	return shield.SHIELD_Testing_OperationRunScenario(
		scenario,
		execCtx,
		standardRunCfg,
	)
}

func runColorFactoryScenario(execCtx shield.SHIELD_Testing_ExecutionContext) shield.SHIELD_Testing_ScenarioRunResult {
	type scenarioInput struct{}
	type scenarioOutput struct {
		ansi string
		rgb  string
	}

	scenario := shield.SHIELD_Testing_ScenarioCreate(
		"scenario_terminal_color_factories",
		"validates that color generation factories produce mathematically correct terminal escape sequences",
		[]shield.SHIELD_Testing_Guard[scenarioInput, scenarioOutput]{
			shield.SHIELD_Testing_GuardCreate(
				"guard_factory_ansi16",
				scenarioInput{},
				shield.SHIELD_Testing_GuardPolicyMustEqual(
					func(actual, expected scenarioOutput) bool {
						return actual.ansi == expected.ansi
					},
					func(output scenarioOutput) string {
						return fmt.Sprintf("%q", output.ansi)
					},
					scenarioOutput{
						ansi: "\033[31m",
					},
				),
			),
			shield.SHIELD_Testing_GuardCreate(
				"guard_factory_truecolor",
				scenarioInput{},
				shield.SHIELD_Testing_GuardPolicyMustEqual(
					func(actual, expected scenarioOutput) bool {
						return actual.rgb == expected.rgb
					},
					func(output scenarioOutput) string {
						return fmt.Sprintf("%q", output.rgb)
					},
					scenarioOutput{
						rgb: "\033[38;2;231;76;60m",
					},
				),
			),
		},
		func(input scenarioInput) (output scenarioOutput, error error) {
			ansiGen := splash.SPLASH_Rendering_TerminalANSI16(31)

			rgbGen := splash.SPLASH_Rendering_TerminalTrueColor(231, 76, 60)

			return scenarioOutput{
				ansi: ansiGen,
				rgb:  rgbGen,
			}, nil
		},
	)

	return shield.SHIELD_Testing_OperationRunScenario(
		scenario,
		execCtx,
		standardRunCfg,
	)
}

type renderOp string

const (
	opIndent renderOp = "INDENT"
	opDedent renderOp = "DEDENT"
	opLine   renderOp = "LINE"
	opInline renderOp = "INLINE"
)

type renderAction struct {
	op   renderOp
	text string
}

func runIndentationLifecycleScenario(execCtx shield.SHIELD_Testing_ExecutionContext) shield.SHIELD_Testing_ScenarioRunResult {
	type scenarioInput struct {
		indentWidth int
		actions     []renderAction
	}
	type scenarioOutput struct {
		renderedContent string
	}

	// "root\n  nested\n    deep\nroot2\n  inline_suffix"
	// "root\n  nested\n    deep\nroot2\ninline_suffix"

	scenario := shield.SHIELD_Testing_ScenarioCreate(
		"scenario_indentation_lifecycle",
		"validates stateful indentation, floor boundaries, and the distinction between line and inline buffering",
		[]shield.SHIELD_Testing_Guard[scenarioInput, scenarioOutput]{
			shield.SHIELD_Testing_GuardCreate(
				"guard_indent_structure",
				scenarioInput{
					indentWidth: 2,
					actions: []renderAction{
						{op: opLine, text: "root"},
						{op: opIndent},
						{op: opLine, text: "nested"},
						{op: opIndent},
						{op: opLine, text: "deep"},
						{op: opDedent},
						{op: opDedent},
						{op: opDedent}, // The over-dedent
						{op: opLine, text: "root2"},
						{op: opIndent},
						{op: opInline, text: "inline_suffix"},
					},
				},
				shield.SHIELD_Testing_GuardPolicyMustEqual(
					func(actual, expected scenarioOutput) bool {
						return actual.renderedContent == expected.renderedContent
					},
					func(output scenarioOutput) string {
						return fmt.Sprintf("%q", output.renderedContent)
					},
					scenarioOutput{
						renderedContent: "root\n  nested\n    deep\nroot2\ninline_suffix",
					},
				),
			),
			shield.SHIELD_Testing_GuardCreate(
				"guard_indent_floor_boundary",
				scenarioInput{
					indentWidth: 4,
					actions: []renderAction{
						{op: opIndent},
						{op: opDedent},
						{op: opDedent},
						{op: opDedent},
						{op: opLine, text: "clamped_to_floor"},
					},
				},
				shield.SHIELD_Testing_GuardPolicyMustEqual(
					func(actual, expected scenarioOutput) bool {
						return actual.renderedContent == expected.renderedContent
					},
					func(output scenarioOutput) string {
						return fmt.Sprintf("%q", output.renderedContent)
					},
					scenarioOutput{
						renderedContent: "clamped_to_floor\n",
					},
				),
			),
		},
		func(input scenarioInput) (output scenarioOutput, error error) {
			renderer := splash.SPLASH_Rendering_TerminalRendererCreate(splash.SPLASH_Rendering_TerminalColorModeNone, nil)

			splash.SPLASH_Rendering_TerminalRendererSetIndentWidth(renderer, input.indentWidth)

			for _, act := range input.actions {
				switch act.op {
				case opIndent:
					splash.SPLASH_Rendering_TerminalRendererIndent(renderer)
				case opDedent:
					splash.SPLASH_Rendering_TerminalRendererDedent(renderer)
				case opLine:
					splash.SPLASH_Rendering_TerminalRendererBufferLine(renderer, act.text)
				case opInline:
					splash.SPLASH_Rendering_TerminalRendererBufferContent(renderer, act.text)
				}
			}

			rendered := splash.SPLASH_Rendering_TerminalRendererRender(renderer)

			return scenarioOutput{
				renderedContent: rendered,
			}, nil
		},
	)

	return shield.SHIELD_Testing_OperationRunScenario(
		scenario,
		execCtx,
		standardRunCfg,
	)
}
