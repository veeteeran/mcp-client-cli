package validation

import (
	"fmt"

	"github.com/viet/mcp-client-cli/internal/manager"
	"github.com/viet/mcp-client-cli/internal/tools/github"
	"github.com/viet/mcp-client-cli/internal/tools/weather"
)

func ValidateParameters(serverName, toolName string, parameters map[string]interface{}) (manager.ToolParameter, error) {
	switch serverName {
	case "github":
		githubParams, validateGitHubParamsError := github.ValidateGitHubParams(toolName, parameters)
		if validateGitHubParamsError != nil {
			return manager.WeatherAlertParams{}, validateGitHubParamsError
		}
		return githubParams, nil
	case "weather":
		weatherParams, validateWeatherParamsError := weather.ValidateWeatherParams(toolName, parameters)
		if validateWeatherParamsError != nil {
			return manager.WeatherAlertParams{}, validateWeatherParamsError
		}
		return weatherParams, nil
	default:
		return nil, fmt.Errorf("could not validate tool parameters server %s not found", serverName)
	}
}
