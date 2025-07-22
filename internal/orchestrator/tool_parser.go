package orchestrator

import (
	"fmt"
	"strings"
)

type ParsedToolSpec struct {
	ServerName    string
	ToolName      string
	RawParameters string
}

func ParseToolSpec(spec string) (ParsedToolSpec, error) {
	serverToolParams := strings.Split(spec, ":")
	if len(serverToolParams) < 2 {
		return ParsedToolSpec{}, fmt.Errorf("missing server name or tool name in tool spec %s", spec)
	}

	serverName := serverToolParams[0]
	if serverName == "" {
		return ParsedToolSpec{}, fmt.Errorf("missing server name in tool spec %s", spec)
	}

	toolAndParams := strings.Split(serverToolParams[1], " ")
	toolName := toolAndParams[0]
	if toolName == "" {
		return ParsedToolSpec{}, fmt.Errorf("missing tool name in tool spec %s", spec)
	}

	var sanitizedToolAndParams []string
	for _, spec := range toolAndParams {
		spec = strings.TrimSpace(spec)
		if spec == "" {
			continue
		}
		sanitizedToolAndParams = append(sanitizedToolAndParams, spec)
	}

	var params = ""
	if len(sanitizedToolAndParams) > 1 {
		params = strings.Join(sanitizedToolAndParams[1:], " ")
	}

	return ParsedToolSpec{
		ServerName:    serverName,
		ToolName:      toolAndParams[0],
		RawParameters: params,
	}, nil

}

func ParseToolSpecs(specs string) ([]ParsedToolSpec, error) {
	// Check input validity first
	if strings.TrimSpace(specs) == "" {
		return nil, fmt.Errorf("empty tool specification")
	}

	// Split and process
	toolSpecs := strings.Split(specs, ",")
	var parsedSpecs []ParsedToolSpec

	for _, spec := range toolSpecs {
		spec = strings.TrimSpace(spec)
		if spec == "" {
			continue // Skip empty specs (handles trailing commas gracefully)
		}

		// Parse individual spec
		parsed, err := ParseToolSpec(spec)
		if err != nil {
			return nil, fmt.Errorf("error parsing tool spec '%s': %w", spec, err)
		}
		parsedSpecs = append(parsedSpecs, parsed)
	}

	if len(parsedSpecs) == 0 {
		return nil, fmt.Errorf("no valid tool specifications found")
	}

	return parsedSpecs, nil
}

type ParsedParameter struct {
	ParamName  string
	ParamValue string
}

func ParseParameters(rawParameters string) ([]ParsedParameter, error) {
	params := strings.Split(rawParameters, " ")
	if len(params) < 1 {
		return nil, fmt.Errorf("could not parse raw parameters, expected space separated string %s", rawParameters)
	}

	var parsedParameters []ParsedParameter
	for _, p := range params {
		param := strings.Split(p, "=")
		if len(param) < 2 {
			return nil, fmt.Errorf("could not parse parameter, expected string containing [paramName]=[paramValue] %s", param)
		}
		parsedParameters = append(parsedParameters, ParsedParameter{ParamName: param[0], ParamValue: param[1]})
	}

	return parsedParameters, nil
}
