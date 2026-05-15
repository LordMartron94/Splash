package tests

import "shield"

func init() {
	cmdOperation := shield.SHIELD_Testing_OperationCreateStateless(
		"operation_splash_terminal",
		"validates the terminal-related behaviours packed inside SPLASH",
		func(_ struct{}, execCtx shield.SHIELD_Testing_ExecutionContext) []shield.SHIELD_Testing_ScenarioRunResult {
			return []shield.SHIELD_Testing_ScenarioRunResult{}
		},
		"SPLASH", "Terminal",
	)

	shield.SHIELD_Registry_OperationRegister(cmdOperation)
}
