package tests

import (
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
		renderedContent string
	}

	const testContent = "this is some test content"

	scenario := shield.SHIELD_Testing_ScenarioCreate[scenarioInput, scenarioOutput](
		"scenario_basic_render",
		"validates basic splash terminal rendering functionality",
		[]shield.SHIELD_Testing_Guard[scenarioInput, scenarioOutput]{
			shield.SHIELD_Testing_GuardCreate[scenarioInput, scenarioOutput](
				"guard_colorless_rendering",
				scenarioInput{testContent: testContent},
				shield.SHIELD_Testing_GuardPolicyMustEqual[scenarioOutput](
					func(actual, expected scenarioOutput) bool {
						return actual.renderedContent == expected.renderedContent
					},
					func(output scenarioOutput) string {
						return output.renderedContent
					},
					scenarioOutput{
						renderedContent: testContent,
					},
				),
			),
		},
		func(input scenarioInput) (output scenarioOutput, error error) {
			renderer := splash.SPLASH_Rendering_TerminalRendererCreate(splash.SPLASH_Rendering_TerminalColorModeNone)
			splash.SPLASH_Rendering_TerminalRendererBufferContent(renderer, input.testContent)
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
