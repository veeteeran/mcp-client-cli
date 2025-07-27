package orchestrator

import (
	"fmt"
	"strconv"

	"github.com/viet/mcp-client-cli/internal/manager"
)

func ConvertParameterValue(mgr *manager.Manager, serverName, toolName, paramName, stringValue string) (interface{}, error) {
	paramType, err := mgr.GetToolParamType(serverName, toolName, paramName)
	if err != nil {
		return nil, err
	}

	switch paramType {
	case "number":
		return strconv.ParseFloat(stringValue, 64)
	case "integer":
		return strconv.Atoi(stringValue)
	case "string":
		return stringValue, nil
	case "boolean":
		return strconv.ParseBool(stringValue)
	default:
		return nil, fmt.Errorf("unsupported parameter type: %s", paramType)
	}
}

// func ConvertParameterValues(mgr *manager.Manager, serverName, toolName string, parsedParameters []ParsedParameter) (map[string]interface{}, error) {
// 	convertedParams := make(map[string]interface{})
// 	for _, parsedParameter := range parsedParameters {
// 		convertedParamValue, convertParamError := ConvertParameterValue(mgr, serverName, toolName, parsedParameter.ParamName, parsedParameter.ParamValue)
// 		if convertParamError != nil {
// 			return convertedParams, convertParamError
// 		}
// 		convertedParams[parsedParameter.ParamName] = convertedParamValue
// 	}

// 	return convertedParams, nil
// }
