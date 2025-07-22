package orchestrator

import (
	"fmt"
	"slices"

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

	var paramNames []string
	for _, pp := range parsedParameters {
		paramNames = append(paramNames, pp.ParamName)
	}

	requiredParameters := tool.InputSchema.Required
	for _, requiredParameter := range requiredParameters {
		if !slices.Contains(paramNames, requiredParameter) {
			return ValidatedOrchestratorSpec{}, fmt.Errorf("missing required parameter for server: %s tool %s", parsedToolsSpec.ServerName, parsedToolsSpec.ToolName)
		}
	}

	convertedParams, convertParamsError := ConvertParameterValues(manager, parsedToolsSpec.ServerName, parsedToolsSpec.ToolName, parsedParameters)
	if convertParamsError != nil {
		return ValidatedOrchestratorSpec{}, convertParamsError
	}

	toolParameters, validateParametersError := validation.ValidateParameters(parsedToolsSpec.ServerName, parsedToolsSpec.ToolName, convertedParams)

	if validateParametersError != nil {
		return ValidatedOrchestratorSpec{}, validateParametersError
	}

	return ValidatedOrchestratorSpec{
		ServerName: parsedToolsSpec.ServerName,
		ToolName:   parsedToolsSpec.ToolName,
		Parameters: toolParameters,
	}, nil
}
