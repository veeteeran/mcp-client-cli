package weather

import (
	"fmt"
	"math"
	"reflect"
	"testing"

	"github.com/viet/mcp-client-cli/internal/manager"
	"github.com/viet/mcp-client-cli/internal/request"
)

func TestNewForecastRequest(t *testing.T) {
	got := NewForecastRequest(1.23, 4.56)
	want := request.DaemonRequest{
		Command: "tool",
		Name:    "weather",
		Tool:    "get-forecast",
		Parameters: map[string]interface{}{
			"latitude":  1.23,
			"longitude": 4.56},
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, wanted %+v", got, want)
	}
}

func TestNewWeatherAlertRequest(t *testing.T) {
	got := NewWeatherAlertRequest("TX")
	want := request.DaemonRequest{
		Command: "tool",
		Name:    "weather",
		Tool:    "get-alerts",
		Parameters: map[string]interface{}{
			"state": "TX",
		},
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, wanted %+v", got, want)
	}
}

func TestValidateWeatherAlertParams_Success(t *testing.T) {
	tests := []struct {
		name     string
		params   map[string]interface{}
		expected manager.WeatherAlertParams
	}{
		{
			name: "one letter lowercased",
			params: map[string]interface{}{
				"state": "tX",
			},
			expected: manager.WeatherAlertParams{
				State: "TX",
			},
		},
		{
			name: "two letters lowercased",
			params: map[string]interface{}{
				"state": "tx",
			},
			expected: manager.WeatherAlertParams{
				State: "TX",
			},
		},
		{
			name: "both letters uppercased",
			params: map[string]interface{}{
				"state": "TX",
			},
			expected: manager.WeatherAlertParams{
				State: "TX",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := validateWeatherAlertParams(tt.params)
			if err != nil {
				t.Errorf("expected no error but got: %v", err)
			}
			if result != tt.expected {
				t.Errorf("expected %+v, got %+v", tt.expected, result)
			}
		})
	}
}

func TestValidateWeatherAlertParams_Error(t *testing.T) {
	tests := []struct {
		name          string
		params        map[string]interface{}
		expectedError string
	}{
		{
			name:          "missing state parameter",
			params:        map[string]interface{}{},
			expectedError: "state missing or invalid type",
		},
		{
			name: "empty state parameter",
			params: map[string]interface{}{
				"state": "",
			},
			expectedError: "state is an empty string but must be two letter abbreviation",
		},
		{
			name: "state parameter is less than two letters",
			params: map[string]interface{}{
				"state": "T",
			},
			expectedError: "state must be two letter abbreviation, received 1",
		},
		{
			name: "state parameter is more than two letters",
			params: map[string]interface{}{
				"state": "TTX",
			},
			expectedError: "state must be two letter abbreviation, received 3",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := validateWeatherAlertParams(tt.params)
			if err == nil {
				t.Errorf("expected error but got none")
			}
			if err.Error() != tt.expectedError {
				t.Errorf("expected error %q, got %q", tt.expectedError, err.Error())
			}
		})
	}
}

func TestValidateForecastParams_Success(t *testing.T) {
	params := map[string]interface{}{
		"latitude":  1.23,
		"longitude": 4.56,
	}
	expected := manager.WeatherForecastParams{
		Latitude:  1.23,
		Longitude: 4.56,
	}

	result, err := validateForecastParams(params)
	if err != nil {
		t.Errorf("expected no error but got: %v", err)
	}

	if result != expected {
		t.Errorf("got %+v, wanted %+v", result, expected)
	}
}

func TestValidateForecastParams_Error(t *testing.T) {
	tests := []struct {
		name          string
		params        map[string]interface{}
		expectedError string
	}{
		{
			name: "missing latitude",
			params: map[string]interface{}{
				"longitude": 4.56,
			},
			expectedError: "latitude missing or invalid type",
		},
		{
			name: "missing longitude",
			params: map[string]interface{}{
				"latitude": 1.23,
			},
			expectedError: "longitude missing or invalid type",
		},
		{
			name: "latitude contains NaN value",
			params: map[string]interface{}{
				"latitude":  math.NaN(),
				"longitude": 4.56,
			},
			expectedError: "latitude is required",
		},
		{
			name: "longitude contains NaN value",
			params: map[string]interface{}{
				"latitude":  1.23,
				"longitude": math.NaN(),
			},
			expectedError: "longitude is required",
		},
		{
			name: "latitude is greater than 90",
			params: map[string]interface{}{
				"latitude":  90.001,
				"longitude": 4.56,
			},
			expectedError: fmt.Sprintf("latitude %f is not valid", 90.001),
		},
		{
			name: "latitude is less than -90",
			params: map[string]interface{}{
				"latitude":  -90.001,
				"longitude": 4.56,
			},
			expectedError: fmt.Sprintf("latitude %f is not valid", -90.001),
		},
		{
			name: "longitude is greater than 180",
			params: map[string]interface{}{
				"latitude":  1.23,
				"longitude": 180.001,
			},
			expectedError: fmt.Sprintf("longitude %f is not valid", 180.001),
		},
		{
			name: "longitude is less than -180",
			params: map[string]interface{}{
				"latitude":  1.23,
				"longitude": -180.001,
			},
			expectedError: fmt.Sprintf("longitude %f is not valid", -180.001),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := validateForecastParams(tt.params)
			if err == nil {
				t.Errorf("expected error but got none")
			}
			if err.Error() != tt.expectedError {
				t.Errorf("expected error %q, got %q", tt.expectedError, err.Error())
			}
		})
	}
}

func TestValidateWeatherParams_Success(t *testing.T) {
	tests := []struct {
		name     string
		toolName string
		params   map[string]interface{}
		expected manager.ToolParameter
	}{
		{
			name:     "valid weather alert params",
			toolName: "get-alerts",
			params: map[string]interface{}{
				"state": "TX",
			},
			expected: manager.WeatherAlertParams{
				State: "TX",
			},
		},
		{
			name:     "valid weather forecast params",
			toolName: "get-forecast",
			params: map[string]interface{}{
				"latitude":  1.23,
				"longitude": 4.56,
			},
			expected: manager.WeatherForecastParams{
				Latitude:  1.23,
				Longitude: 4.56,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := ValidateWeatherParams(tt.toolName, tt.params)
			if err != nil {
				t.Errorf("expected no error but got: %v", err)
			}

			if result != tt.expected {
				t.Errorf("got %+v, wanted %+v", result, tt.expected)
			}
		})
	}
}

func TestValidateWeatherParams_Error(t *testing.T) {
	params := map[string]interface{}{}
	expectedError := "could not validate weather params, tool \"invalid-tool\" does not exist"
	_, err := ValidateWeatherParams("invalid-tool", params)

	if err == nil {
		t.Errorf("expected error but got none")
	}
	if err.Error() != expectedError {
		t.Errorf("expected error %q, got %q", expectedError, err.Error())
	}
}
