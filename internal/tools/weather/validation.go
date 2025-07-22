package weather

import (
	"fmt"

	"github.com/viet/mcp-client-cli/internal/manager"
)

func validateWeatherAlertParams(parameters map[string]interface{}) (manager.WeatherAlertParams, error) {
	state, ok := parameters["state"].(string)
	if !ok {
		return manager.WeatherAlertParams{}, fmt.Errorf("state missing or invalid type")
	}

	return manager.WeatherAlertParams{
		State: state,
	}, nil
}

func ValidateGetForecastParams(latitude float64, longitude float64) error {
	if latitude > 90 || latitude < -90 {
		return fmt.Errorf("latitude %f is not valid", latitude)
	}

	if longitude > 180 || longitude < -180 {
		return fmt.Errorf("longitude %f is not valid", longitude)
	}

	return nil
}

func validateForecastParams(parameters map[string]interface{}) (manager.WeatherForecastParams, error) {
	latitude, ok := parameters["latitude"].(float64)
	if !ok {
		return manager.WeatherForecastParams{}, fmt.Errorf("latitude missing or invalid type")
	}

	longitude, ok := parameters["longitude"].(float64)
	if !ok {
		return manager.WeatherForecastParams{}, fmt.Errorf("longitude missing or invalid type")
	}

	forecastParamsError := ValidateGetForecastParams(latitude, longitude)
	if forecastParamsError != nil {
		return manager.WeatherForecastParams{}, forecastParamsError
	}

	return manager.WeatherForecastParams{
		Latitude:  latitude,
		Longitude: longitude,
	}, nil
}

func ValidateWeatherParams(toolName string, parameters map[string]interface{}) (manager.ToolParameter, error) {
	switch toolName {
	case "get-alerts":
		weatherAlertParams, validateWeatherAlertError := validateWeatherAlertParams(parameters)
		if validateWeatherAlertError != nil {
			return manager.WeatherAlertParams{}, validateWeatherAlertError
		}
		return weatherAlertParams, nil
	case "get-forecast":
		weatherForecastParams, validateForecastParamsError := validateForecastParams(parameters)
		if validateForecastParamsError != nil {
			return manager.WeatherForecastParams{}, validateForecastParamsError
		}

		return weatherForecastParams, nil
	default:
		return nil, fmt.Errorf("could not validate weather params, tool %s does not exist", toolName)
	}
}
