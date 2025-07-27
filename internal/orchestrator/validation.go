package orchestrator

import (
	"github.com/viet/mcp-client-cli/internal/manager"
	"github.com/viet/mcp-client-cli/internal/tools/validation"
)

func ValidateOrchestratorSpec(manager *manager.Manager, parsedToolsSpec ParsedToolSpec) (ValidatedOrchestratorSpec, error) {
	tool, findToolError := manager.FindTool(parsedToolsSpec.ServerName, parsedToolsSpec.ToolName)
	if findToolError != nil {
		return ValidatedOrchestratorSpec{}, findToolError
	}

	parsedParameters, parseParametersError := ParseParameters(parsedToolsSpec.RawParameters)
	if parseParametersError != nil {
		return ValidatedOrchestratorSpec{}, parseParametersError
	}

	validatedParameters, validateError := validation.ValidateWithSchema(parsedParameters, tool.InputSchema, parsedToolsSpec.ServerName, parsedToolsSpec.ToolName)
	if validateError != nil {
		return ValidatedOrchestratorSpec{}, validateError
	}
	return ValidatedOrchestratorSpec{
		ServerName: parsedToolsSpec.ServerName,
		ToolName:   parsedToolsSpec.ToolName,
		Parameters: validatedParameters,
	}, nil
}
