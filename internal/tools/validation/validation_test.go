package validation

import (
	"testing"

	"github.com/viet/mcp-client-cli/internal/manager"
)

var inputSchema = manager.ToolsInputSchema{
	Type: "object",
	Properties: map[string]interface{}{
		"foo": map[string]interface{}{
			"type": "string",
		},
		"bar": map[string]interface{}{
			"type": "integer",
		},
		"baz": map[string]interface{}{
			"type": "boolean",
		},
		"fizz": map[string]interface{}{
			"type": "number",
		},
	},
	Required: []string{"foo", "bar"},
}

// func TestValidateWithSchema_Success(t *testing.T) {
// 	rawParams := map[string]interface{}{"foo": "required", "bar": "1", "baz": "false", "fizz": "1.23"}
// 	_, err := ValidateWithSchema(rawParams, inputSchema, "serverName", "toolName")
// 	if err != nil {
// 		t.Errorf("expected no error but got: %v", err)
// 	}
// }

func TestValidateWithSchema_Error(t *testing.T) {
	tests := []struct {
		name          string
		rawParams     map[string]interface{}
		expectedError string
	}{
		{
			name:          "missing required param",
			rawParams:     map[string]interface{}{"baz": "not required", "bar": "1"},
			expectedError: "missing required param: foo",
		},
		{
			name:          "invalid param",
			rawParams:     map[string]interface{}{"invalid-param": "not required", "bar": "1", "foo": "required"},
			expectedError: "param: invalid-param not found in tool schema",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ValidateWithSchema(tt.rawParams, inputSchema, "serverName", "toolName")
			if err == nil {
				t.Errorf("expected error but got: %v", err)
			}
			if err.Error() != tt.expectedError {
				t.Errorf("expected error %q, got %q", tt.expectedError, err.Error())
			}
		})
	}
}

func TestGetTypeFromSchema_Error(t *testing.T) {
	tests := []struct {
		name          string
		paramName     string
		schema        manager.ToolsInputSchema
		expectedError string
	}{
		{
			name:      "invalid param",
			paramName: "invalid-param",
			schema: manager.ToolsInputSchema{
				Type: "object",
				Properties: map[string]interface{}{
					"foo": map[string]interface{}{},
					"bar": map[string]interface{}{},
				},
				Required: []string{"foo", "bar"},
			},
			expectedError: "param: invalid-param not found in tool schema",
		},
		{
			name:      "invalid parameter schema",
			paramName: "bad-param",
			schema: manager.ToolsInputSchema{
				Type: "object",
				Properties: map[string]interface{}{
					"foo": map[string]interface{}{
						"type": "string",
					},
					"bad-param": "string-not-map",
				},
				Required: []string{"foo"},
			},
			expectedError: "invalid type for properties, expected object but received string",
		},
		{
			name:      "missing type in properties",
			paramName: "missing-type",
			schema: manager.ToolsInputSchema{
				Type: "object",
				Properties: map[string]interface{}{
					"foo": map[string]interface{}{
						"type": "string",
					},
					"missing-type": map[string]interface{}{},
				},
				Required: []string{"foo"},
			},
			expectedError: "no type specified for parameter missing-type",
		},
		{
			name:      "non primitive type",
			paramName: "non-primitive-type",
			schema: manager.ToolsInputSchema{
				Type: "object",
				Properties: map[string]interface{}{
					"foo": map[string]interface{}{
						"type": "string",
					},
					"non-primitive-type": map[string]interface{}{
						"type": []string{"string", "number"},
					},
				},
				Required: []string{"foo"},
			},
			expectedError: "unsupported type format for parameter non-primitive-type, only basic types (string, number, integer, boolean) are supported, got []string",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := getTypeFromSchema(tt.schema, tt.paramName)
			if err == nil {
				t.Errorf("expected error but got: %v", err)
			}
			if err.Error() != tt.expectedError {
				t.Errorf("expected error %q, got %q", tt.expectedError, err.Error())
			}
		})
	}
}

func TestConvertParameterValue_Error(t *testing.T) {
	tests := []struct {
		name          string
		rawValue      string
		paramType     string
		expectedError string
	}{
		{
			name:          "non primitive type",
			rawValue:      `["one", "two"]`,
			paramType:     `[]string`,
			expectedError: "unsupported parameter type: []string",
		},
		{
			name:          "mismatched type",
			rawValue:      "one",
			paramType:     "integer",
			expectedError: `strconv.Atoi: parsing "one": invalid syntax`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := convertParameterValue(tt.rawValue, tt.paramType)
			if err == nil {
				t.Errorf("expected error but got: %v", err)
			}
			if err.Error() != tt.expectedError {
				t.Errorf("expected error %q, got %q", tt.expectedError, err.Error())
			}
		})
	}
}
