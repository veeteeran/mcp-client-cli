package weather

import (
	"fmt"
	"reflect"
	"testing"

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

func TestValidateWeatherAlertDomain_Success(t *testing.T) {
	tests := []struct {
		name     string
		params   map[string]interface{}
		expected map[string]interface{}
	}{
		{
			name: "one letter lowercased",
			params: map[string]interface{}{
				"state": "tX",
			},
			expected: map[string]interface{}{
				"state": "TX",
			},
		},
		{
			name: "two letters lowercased",
			params: map[string]interface{}{
				"state": "tx",
			},
			expected: map[string]interface{}{
				"state": "TX",
			},
		},
		{
			name: "both letters uppercased",
			params: map[string]interface{}{
				"state": "TX",
			},
			expected: map[string]interface{}{
				"state": "TX",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := validateWeatherAlertDomain(tt.params)
			if err != nil {
				t.Errorf("expected no error but got: %v", err)
			}
			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("expected %+v, got %+v", tt.expected, result)
			}
		})
	}
}

func TestValidateWeatherAlertDomain_Error(t *testing.T) {
	tests := []struct {
		name          string
		params        map[string]interface{}
		expectedError string
	}{
		{
			name:          "state parameter not string",
			params:        map[string]interface{}{"state": 1},
			expectedError: fmt.Sprintf("expected state parameter to be a string but received %T", 1),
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
			_, err := validateWeatherAlertDomain(tt.params)
			if err == nil {
				t.Errorf("expected error but got none")
			}
			if err.Error() != tt.expectedError {
				t.Errorf("expected error %q, got %q", tt.expectedError, err.Error())
			}
		})
	}
}

func TestValidateWeatherForecastDomain_Success(t *testing.T) {
	params := map[string]interface{}{
		"latitude":  1.23,
		"longitude": 4.56,
	}

	err := validateWeatherForecastDomain(params)
	if err != nil {
		t.Errorf("expected no error but got: %v", err)
	}
}

func TestValidateWeatherForecastDomain_Error(t *testing.T) {
	str := "string not float"
	tests := []struct {
		name          string
		params        map[string]interface{}
		expectedError string
	}{
		{
			name: "latitude parameter not float64",
			params: map[string]interface{}{
				"latitude":  str,
				"longitude": 4.56,
			},
			expectedError: fmt.Sprintf("expected latitude to be a float64 but received %T", str),
		},
		{
			name: "longitude parameter not float64",
			params: map[string]interface{}{
				"latitude":  1.23,
				"longitude": str,
			},
			expectedError: fmt.Sprintf("expected longitude to be a float64 but received %T", str),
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
			err := validateWeatherForecastDomain(tt.params)
			if err == nil {
				t.Errorf("expected error but got none")
			}
			if err.Error() != tt.expectedError {
				t.Errorf("expected error %q, got %q", tt.expectedError, err.Error())
			}
		})
	}
}

func TestValidateWeatherDomain_Success(t *testing.T) {
	tests := []struct {
		name     string
		toolName string
		params   map[string]interface{}
		expected map[string]interface{}
	}{
		{
			name:     "valid weather alert params",
			toolName: "get-alerts",
			params: map[string]interface{}{
				"state": "tX",
			},
			expected: map[string]interface{}{
				"state": "TX",
			},
		},
		{
			name:     "valid weather forecast params",
			toolName: "get-forecast",
			params: map[string]interface{}{
				"latitude":  1.23,
				"longitude": 4.56,
			},
			expected: map[string]interface{}{
				"latitude":  1.23,
				"longitude": 4.56,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := ValidateWeatherDomain(tt.toolName, tt.params)
			if err != nil {
				t.Errorf("expected no error but got: %v", err)
			}

			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("got %+v, wanted %+v", result, tt.expected)
			}
		})
	}
}

func TestValidateWeatherDomain_Error(t *testing.T) {
	params := map[string]interface{}{}
	expectedError := "could not validate weather params, tool \"invalid-tool\" does not exist"
	_, err := ValidateWeatherDomain("invalid-tool", params)

	if err == nil {
		t.Errorf("expected error but got none")
	}
	if err.Error() != expectedError {
		t.Errorf("expected error %q, got %q", expectedError, err.Error())
	}
}
