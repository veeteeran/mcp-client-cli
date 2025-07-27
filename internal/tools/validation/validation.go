package validation

import (
	"fmt"
	"strconv"

	"github.com/viet/mcp-client-cli/internal/manager"
	"github.com/viet/mcp-client-cli/internal/tools/github"
	"github.com/viet/mcp-client-cli/internal/tools/weather"
)

func ValidateWithSchema(rawParams map[string]interface{}, schema manager.ToolsInputSchema, serverName, toolName string) (map[string]interface{}, error) {
	for _, requiredParam := range schema.Required {
		if _, exists := rawParams[requiredParam]; !exists {
			return nil, fmt.Errorf("missing required param: %s", requiredParam)
		}
	}

	validatedParams := make(map[string]interface{})
	for paramName, rawValue := range rawParams {
		paramType, getTypeFromSchemaError := getTypeFromSchema(schema, paramName)

		if getTypeFromSchemaError != nil {
			return nil, getTypeFromSchemaError
		}

		convertedValue, convertError := convertParameterValue(rawValue, paramType)
		if convertError != nil {
			return nil, convertError
		}

		validatedParams[paramName] = convertedValue
	}

	validatedDomainParams, domainError := validateDomainSpecific(validatedParams, serverName, toolName)
	if domainError != nil {
		return nil, domainError
	}

	return validatedDomainParams, nil
}

func getTypeFromSchema(schema manager.ToolsInputSchema, paramName string) (string, error) {
	properties, exists := schema.Properties[paramName]
	if !exists {
		return "", fmt.Errorf("param: %s not found in tool schema", paramName)
	}

	propertiesMap, ok := properties.(map[string]interface{})
	if !ok {
		return "", fmt.Errorf("invalid type for properties, expected object but received %T", properties)
	}

	paramType, exists := propertiesMap["type"]
	if !exists {
		return "", fmt.Errorf("no type specified for parameter %s", paramName)
	}

	typeStr, ok := paramType.(string)
	if !ok {
		return "", fmt.Errorf("unsupported type format for parameter %s, only basic types (string, number, integer, boolean) are supported, got %T", paramName, paramType)
	}

	return typeStr, nil
}

func convertParameterValue(rawValue interface{}, paramType string) (interface{}, error) {
	switch paramType {
	case "number":
		if rawValueFloat, ok := rawValue.(float64); ok {
			return rawValueFloat, nil
		}

		if rawValueString, ok := rawValue.(string); ok {
			parsedFloat, err := strconv.ParseFloat(rawValueString, 64)
			if err != nil {
				return nil, err
			}
			return parsedFloat, nil
		}

		return nil, fmt.Errorf("cannot convert type %T to float64", rawValue)
	case "integer":
		// Handle JSON numbers (which are float64) - https://github.com/square/go-jose/issues/351
		if rawValueFloat, ok := rawValue.(float64); ok {
			return int(rawValueFloat), nil
		}

		if rawValueString, ok := rawValue.(string); ok {
			parsedInt, err := strconv.Atoi(rawValueString)
			if err != nil {
				return nil, err
			}
			return parsedInt, nil
		}

		return nil, fmt.Errorf("cannot convert type %T to int", rawValue)
	case "string":
		if _, ok := rawValue.(string); !ok {
			return nil, fmt.Errorf("expected type string but received type %T", rawValue)
		}
		return rawValue, nil
	case "boolean":
		if rawValueBool, ok := rawValue.(bool); ok {
			return rawValueBool, nil
		}

		if rawValueString, ok := rawValue.(string); ok {
			parsedBool, err := strconv.ParseBool(rawValueString)
			if err != nil {
				return nil, err
			}
			return parsedBool, nil
		}

		return nil, fmt.Errorf("cannot convert type %T to bool", rawValue)
	default:
		return nil, fmt.Errorf("unsupported parameter type: %s", paramType)
	}
}

// func validateWeatherAlertDomain(parameters map[string]interface{}) (map[string]interface{}, error) {
// 	state, ok := parameters["state"].(string)
// 	if !ok {
// 		return nil, fmt.Errorf("expected state parameter to be a string but received %T", parameters["state"])
// 	}

// 	if len(state) != 2 {
// 		return nil, fmt.Errorf("state must be two letter abbreviation, received %d", len(state))
// 	}

// 	return map[string]interface{}{
// 		"state": strings.ToUpper(state),
// 	}, nil
// }

// func validateWeatherDomain(toolName string, parameters map[string]interface{}) (map[string]interface{}, error) {
// 	switch toolName {
// 	case "get-alerts":
// 		weatherAlertParams, validateWeatherAlertError := validateWeatherAlertDomain(parameters)
// 		if validateWeatherAlertError != nil {
// 			return nil, validateWeatherAlertError
// 		}
// 		return weatherAlertParams, nil
// 	case "get-forecast":
// 		validateForecastParamsError := validateWeatherForecastDomain(parameters)
// 		if validateForecastParamsError != nil {
// 			return nil, validateForecastParamsError
// 		}

// 		return parameters, nil
// 	default:
// 		return nil, fmt.Errorf("could not validate weather params, tool %q does not exist", toolName)
// 	}
// }

// func validateWeatherForecastDomain(parameters map[string]interface{}) error {
// 	latitude, ok := parameters["latitude"].(float64)
// 	if !ok {
// 		return fmt.Errorf("expected latitude to be a float64 but received %T", parameters["latitude"])
// 	}

// 	longitude, ok := parameters["longitude"].(float64)
// 	if !ok {
// 		return fmt.Errorf("expected longitude to be a float64 but received %T", parameters["longitude"])
// 	}

// 	if latitude > 90 || latitude < -90 {
// 		return fmt.Errorf("latitude %f is not valid", latitude)
// 	}

// 	if longitude > 180 || longitude < -180 {
// 		return fmt.Errorf("longitude %f is not valid", longitude)
// 	}

// 	return nil
// }

func validateDomainSpecific(parameters map[string]interface{}, serverName, toolName string) (map[string]interface{}, error) {
	switch serverName {
	case "weather":
		validatedWeatherParams, err := weather.ValidateWeatherDomain(toolName, parameters)
		if err != nil {
			return nil, err
		}

		return validatedWeatherParams, nil
	case "github":
		err := github.ValidateGitHubDomain(toolName, parameters)
		if err != nil {
			return nil, err
		}

		return parameters, nil
	default:
		return nil, fmt.Errorf("could not validate params for server: %s", serverName)
	}
}

// func validateRepoParamsNew(parameters map[string]interface{}) error {
// 	repo, ok := parameters["repo"].(string)
// 	if !ok {
// 		return fmt.Errorf("expected repo parameter to be type string but received %T", parameters["repo"])
// 	}

// 	// Check for exactly one forward slash
// 	if strings.Count(repo, "/") != 1 {
// 		return fmt.Errorf("repo must be in format 'owner/repo'")
// 	}

// 	// Check both parts are non-empty
// 	parts := strings.Split(repo, "/")
// 	if parts[0] == "" || parts[1] == "" {
// 		return fmt.Errorf("owner or repo is empty, must be in format 'owner/repo'")
// 	}

// 	// Check for whitespace (spaces/tabs)
// 	if strings.Contains(repo, " ") || strings.Contains(repo, "\t") {
// 		return fmt.Errorf("repo cannot contain spaces")
// 	}

// 	return nil
// }

// func validateLimitParam(parameters map[string]interface{}) error {
// 	if limitValue, exists := parameters["limit"]; exists {
// 		limitFloat, ok := limitValue.(float64)
// 		if !ok {
// 			return fmt.Errorf("expected limit parameter to be type int but received %T", limitValue)
// 		}

// 		limitInt := int(limitFloat)
// 		if limitInt < 1 || limitInt > 100 {
// 			return fmt.Errorf("limit parameter minimum is 1 and maximum is 100 but received %d", limitInt)
// 		}
// 	}

// 	return nil
// }

// func validateStateParam(parameters map[string]interface{}) error {
// 	if stateValue, exists := parameters["state"]; exists {
// 		stateStr, ok := stateValue.(string)
// 		if !ok {
// 			return fmt.Errorf("expected state parameter to be type string but received %T", stateValue)
// 		}
// 		validState := []string{"open", "closed", "all"}

// 		if !slices.Contains(validState, stateStr) {
// 			return fmt.Errorf("state parameter can be 'open', 'closed', or 'all' but received %s", stateStr)
// 		}
// 	}

// 	return nil
// }

// func validateSortParam(parameters map[string]interface{}) error {
// 	if sortValue, exists := parameters["sort"]; exists {
// 		sortStr, ok := sortValue.(string)
// 		if !ok {
// 			return fmt.Errorf("expected sort parameter to be type string but received %T", sortValue)
// 		}
// 		validSort := []string{"created", "updated", "comments"}

// 		if !slices.Contains(validSort, sortStr) {
// 			return fmt.Errorf("sort parameter can be 'created', 'updated', or 'comments' but received %s", sortStr)
// 		}
// 	}

// 	return nil
// }

// func validateDirectionParam(parameters map[string]interface{}) error {
// 	if directionValue, exists := parameters["direction"]; exists {
// 		directionStr, ok := directionValue.(string)
// 		if !ok {
// 			return fmt.Errorf("expected direction parameter to be type string but received %T", directionValue)
// 		}
// 		validDirection := []string{"asc", "desc"}

// 		if !slices.Contains(validDirection, directionStr) {
// 			return fmt.Errorf("direction parameter can be 'asc' or 'desc' but received %s", directionStr)
// 		}
// 	}

// 	return nil
// }

// func validateSearchCodeDomain(parameters map[string]interface{}) error {
// 	if _, exists := parameters["repo"]; exists {
// 		if err := validateRepoParamsNew(parameters); err != nil {
// 			return err
// 		}
// 	}

// 	if limitParamErr := validateLimitParam(parameters); limitParamErr != nil {
// 		return limitParamErr
// 	}

// 	return nil
// }

// func validateGitHubListDomain(parameters map[string]interface{}) error {
// 	if repoParamErr := validateRepoParamsNew(parameters); repoParamErr != nil {
// 		return repoParamErr
// 	}

// 	if limitParamErr := validateLimitParam(parameters); limitParamErr != nil {
// 		return limitParamErr
// 	}

// 	if stateParamErr := validateStateParam(parameters); stateParamErr != nil {
// 		return stateParamErr
// 	}

// 	if sortParamErr := validateSortParam(parameters); sortParamErr != nil {
// 		return sortParamErr
// 	}

// 	if directionParamErr := validateDirectionParam(parameters); directionParamErr != nil {
// 		return directionParamErr
// 	}

// 	return nil
// }

// func validateRecentCommitsDomain(parameters map[string]interface{}) error {
// 	if repoParamError := validateRepoParamsNew(parameters); repoParamError != nil {
// 		return repoParamError
// 	}

// 	if limitParamError := validateLimitParam(parameters); limitParamError != nil {
// 		return limitParamError
// 	}

// 	return nil
// }

// func validateGitHubDomain(toolName string, parameters map[string]interface{}) error {
// 	switch toolName {
// 	case "get-pull-requests":
// 		validateError := validateGitHubListDomain(parameters)
// 		if validateError != nil {
// 			return validateError
// 		}

// 		return nil
// 	case "get-repo-info":
// 		validateError := validateRepoParamsNew(parameters)
// 		if validateError != nil {
// 			return validateError
// 		}

// 		return nil
// 	case "get-recent-commits":
// 		if validateError := validateRecentCommitsDomain(parameters); validateError != nil {
// 			return validateError
// 		}

// 		return nil
// 	case "list-issues":
// 		validateError := validateGitHubListDomain(parameters)
// 		if validateError != nil {
// 			return validateError
// 		}

// 		return nil
// 	case "search-code":
// 		validateError := validateSearchCodeDomain(parameters)
// 		if validateError != nil {
// 			return validateError
// 		}

// 		return nil
// 	default:
// 		return fmt.Errorf("could not validate github params, tool %s does not exist", toolName)
// 	}
// }
