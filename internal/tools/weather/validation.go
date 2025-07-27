package weather

import (
	"fmt"
	"strings"
)

// func validateWeatherAlertParams(parameters map[string]interface{}) (manager.WeatherAlertParams, error) {
// 	state, ok := parameters["state"].(string)
// 	if !ok {
// 		return manager.WeatherAlertParams{}, fmt.Errorf("state missing or invalid type")
// 	}

// 	if state == "" {
// 		return manager.WeatherAlertParams{}, fmt.Errorf("state is an empty string but must be two letter abbreviation")
// 	}

// 	if len(state) != 2 {
// 		return manager.WeatherAlertParams{}, fmt.Errorf("state must be two letter abbreviation, received %d", len(state))
// 	}

// 	santizedState := strings.ToUpper(state)

// 	return manager.WeatherAlertParams{
// 		State: santizedState,
// 	}, nil
// }

// func validateForecastParams(parameters map[string]interface{}) (manager.WeatherForecastParams, error) {
// 	latitude, ok := parameters["latitude"].(float64)
// 	if !ok {
// 		return manager.WeatherForecastParams{}, fmt.Errorf("latitude missing or invalid type")
// 	}

// 	longitude, ok := parameters["longitude"].(float64)
// 	if !ok {
// 		return manager.WeatherForecastParams{}, fmt.Errorf("longitude missing or invalid type")
// 	}

// 	if math.IsNaN(latitude) {
// 		return manager.WeatherForecastParams{}, fmt.Errorf("latitude is required")
// 	}

// 	if math.IsNaN(longitude) {
// 		return manager.WeatherForecastParams{}, fmt.Errorf("longitude is required")
// 	}

// 	if latitude > 90 || latitude < -90 {
// 		return manager.WeatherForecastParams{}, fmt.Errorf("latitude %f is not valid", latitude)
// 	}

// 	if longitude > 180 || longitude < -180 {
// 		return manager.WeatherForecastParams{}, fmt.Errorf("longitude %f is not valid", longitude)
// 	}

// 	return manager.WeatherForecastParams{
// 		Latitude:  latitude,
// 		Longitude: longitude,
// 	}, nil
// }

// func ValidateWeatherParams(toolName string, parameters map[string]interface{}) (manager.ToolParameter, error) {
// 	switch toolName {
// 	case "get-alerts":
// 		weatherAlertParams, validateWeatherAlertError := validateWeatherAlertParams(parameters)
// 		if validateWeatherAlertError != nil {
// 			return manager.WeatherAlertParams{}, validateWeatherAlertError
// 		}
// 		return weatherAlertParams, nil
// 	case "get-forecast":
// 		weatherForecastParams, validateForecastParamsError := validateForecastParams(parameters)
// 		if validateForecastParamsError != nil {
// 			return manager.WeatherForecastParams{}, validateForecastParamsError
// 		}

// 		return weatherForecastParams, nil
// 	default:
// 		return nil, fmt.Errorf("could not validate weather params, tool %q does not exist", toolName)
// 	}
// }

func validateWeatherAlertDomain(parameters map[string]interface{}) (map[string]interface{}, error) {
	state, ok := parameters["state"].(string)
	if !ok {
		return nil, fmt.Errorf("expected state parameter to be a string but received %T", parameters["state"])
	}

	if len(state) != 2 {
		return nil, fmt.Errorf("state must be two letter abbreviation, received %d", len(state))
	}

	return map[string]interface{}{
		"state": strings.ToUpper(state),
	}, nil
}

func ValidateWeatherDomain(toolName string, parameters map[string]interface{}) (map[string]interface{}, error) {
	switch toolName {
	case "get-alerts":
		weatherAlertParams, validateWeatherAlertError := validateWeatherAlertDomain(parameters)
		if validateWeatherAlertError != nil {
			return nil, validateWeatherAlertError
		}
		return weatherAlertParams, nil
	case "get-forecast":
		validateForecastParamsError := validateWeatherForecastDomain(parameters)
		if validateForecastParamsError != nil {
			return nil, validateForecastParamsError
		}

		return parameters, nil
	default:
		return nil, fmt.Errorf("could not validate weather params, tool %q does not exist", toolName)
	}
}

func validateWeatherForecastDomain(parameters map[string]interface{}) error {
	latitude, ok := parameters["latitude"].(float64)
	if !ok {
		return fmt.Errorf("expected latitude to be a float64 but received %T", parameters["latitude"])
	}

	longitude, ok := parameters["longitude"].(float64)
	if !ok {
		return fmt.Errorf("expected longitude to be a float64 but received %T", parameters["longitude"])
	}

	if latitude > 90 || latitude < -90 {
		return fmt.Errorf("latitude %f is not valid", latitude)
	}

	if longitude > 180 || longitude < -180 {
		return fmt.Errorf("longitude %f is not valid", longitude)
	}

	return nil
}
