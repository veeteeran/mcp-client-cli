package daemon

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/viet/mcp-client-cli/internal/manager"
	"github.com/viet/mcp-client-cli/internal/orchestrator"
	"github.com/viet/mcp-client-cli/internal/request"
	"github.com/viet/mcp-client-cli/internal/response"
	"github.com/viet/mcp-client-cli/internal/tools/github"
	"github.com/viet/mcp-client-cli/internal/tools/weather"
)

type Daemon struct {
	manager *manager.Manager
	server  *http.Server
}

type ValidatedOrchestrationSpec struct {
	ServerName string
	ToolName   string
	Parameters manager.ToolParameter
}

func (d *Daemon) validateOrchestrationSpec(parsedToolsSpec orchestrator.ParsedToolSpec) (ValidatedOrchestrationSpec, error) {
	tool, findToolError := d.manager.FindTool(parsedToolsSpec.ServerName, parsedToolsSpec.ToolName)
	if findToolError != nil {
		return ValidatedOrchestrationSpec{}, findToolError
	}

	parsedParameters, parseParametersError := orchestrator.ParseParameters(parsedToolsSpec.RawParameters)
	if parseParametersError != nil {
		return ValidatedOrchestrationSpec{}, parseParametersError
	}

	var paramNames []string
	for _, pp := range parsedParameters {
		paramNames = append(paramNames, pp.ParamName)
	}

	requiredParameters := tool.InputSchema.Required
	for _, requiredParameter := range requiredParameters {
		if !slices.Contains(paramNames, requiredParameter) {
			return ValidatedOrchestrationSpec{}, fmt.Errorf("missing required parameter for server: %s tool %s", parsedToolsSpec.ServerName, parsedToolsSpec.ToolName)
		}
	}

	convertedParams, convertParamsError := orchestrator.ConvertParameterValues(d.manager, parsedToolsSpec.ServerName, parsedToolsSpec.ToolName, parsedParameters)
	if convertParamsError != nil {
		return ValidatedOrchestrationSpec{}, convertParamsError
	}

	toolParameters, validateParametersError := validateParameters(parsedToolsSpec.ServerName, parsedToolsSpec.ToolName, convertedParams)

	if validateParametersError != nil {
		return ValidatedOrchestrationSpec{}, validateParametersError
	}

	return ValidatedOrchestrationSpec{
		ServerName: parsedToolsSpec.ServerName,
		ToolName:   parsedToolsSpec.ToolName,
		Parameters: toolParameters,
	}, nil
}

func validateParameters(serverName, toolName string, parameters map[string]interface{}) (manager.ToolParameter, error) {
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

func (d *Daemon) sendToolError(w http.ResponseWriter, err error, statusCode int) {
	res := response.ToolResponse{
		BaseResponse: response.BaseResponse{Success: false, Error: err.Error()},
	}
	response.SendJSONResponse(w, res, statusCode)
}

func (d *Daemon) sendToolSuccess(w http.ResponseWriter, result manager.ToolResult) {
	res := response.ToolResponse{
		BaseResponse: response.BaseResponse{Success: true},
		Result:       result,
	}
	response.SendJSONResponse(w, res, http.StatusOK)
}

func NewDaemon(m *manager.Manager) *Daemon {
	s := &http.Server{
		Addr:    ":8080",
		Handler: nil,
	}
	return &Daemon{
		manager: m,
		server:  s,
	}
}

func (d *Daemon) handleStart(w http.ResponseWriter, req request.DaemonRequest) {
	err := d.manager.StartProject(req.Name)
	if err != nil {
		res := response.StartResponse{
			BaseResponse: response.BaseResponse{Success: false, Error: err.Error()},
		}
		response.SendJSONResponse(w, res, http.StatusInternalServerError)
		return
	}

	res := response.StartResponse{
		BaseResponse: response.BaseResponse{Success: true},
		Message:      fmt.Sprintf("Project %s started successfully", req.Name),
	}
	response.SendJSONResponse(w, res, http.StatusOK)
}

func (d *Daemon) handleStop(w http.ResponseWriter, req request.DaemonRequest) {
	d.manager.StopProject(req.Name)

	res := response.StopResponse{
		BaseResponse: response.BaseResponse{Success: true},
		Message:      fmt.Sprintf("Project %s stopped successfully", req.Name),
	}
	response.SendJSONResponse(w, res, http.StatusOK)
}

func (d *Daemon) handleProjectStatus(w http.ResponseWriter) {
	status := d.manager.GetProjectStatus()

	res := response.StatusResponse{
		BaseResponse: response.BaseResponse{Success: true},
		Projects:     status,
	}
	response.SendJSONResponse(w, res, http.StatusOK)
}

func (d *Daemon) handleHealthCheck(w http.ResponseWriter, req request.DaemonRequest) {
	timeoutStr, ok := req.Parameters["timeout"].(string)
	if !ok {
		res := response.HealthResponse{
			BaseResponse: response.BaseResponse{Success: false, Error: "timeout missing"},
		}
		response.SendJSONResponse(w, res, http.StatusBadRequest)
		return
	}

	timeout, err := time.ParseDuration(timeoutStr)
	if err != nil {
		res := response.HealthResponse{
			BaseResponse: response.BaseResponse{Success: false, Error: err.Error()},
		}
		response.SendJSONResponse(w, res, http.StatusInternalServerError)
		return
	}

	results := d.manager.CheckHealth(timeout)

	res := response.HealthResponse{
		BaseResponse: response.BaseResponse{Success: true},
		Results:      results,
	}
	response.SendJSONResponse(w, res, http.StatusOK)

}

func (d *Daemon) handleToolCall(w http.ResponseWriter, req request.DaemonRequest) {
	if req.Tool == "" {
		res := response.ToolResponse{
			BaseResponse: response.BaseResponse{
				Success: false,
				Error:   "name of the tool is missing",
			},
		}
		response.SendJSONResponse(w, res, http.StatusBadRequest)
		return
	}

	validatedParams, validateError := validateParameters(req.Name, req.Tool, req.Parameters)
	if validateError != nil {
		d.sendToolError(w, validateError, http.StatusBadRequest)
		return
	}

	toolResult, toolCallError := d.manager.CallTool(req.Name, req.Tool, validatedParams)
	if toolCallError != nil {
		d.sendToolError(w, toolCallError, http.StatusInternalServerError)
		return
	}

	d.sendToolSuccess(w, toolResult)
}

func requiresName(command string) bool {
	return command != "status" && command != "health" && command != "daemon-stop" && command != "orchestrate"
}

func (d *Daemon) handleRequest(w http.ResponseWriter, r *http.Request) {
	// Only accept POST requests
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req request.DaemonRequest
	if decodeError := json.NewDecoder(r.Body).Decode(&req); decodeError != nil {
		res := response.BaseResponse{
			Success: false,
			Error:   decodeError.Error(),
		}
		response.SendJSONResponse(w, res, http.StatusBadRequest)
		return
	}

	if req.Name == "" && requiresName(req.Command) {
		res := response.BaseResponse{
			Success: false,
			Error:   "name of the server is missing",
		}
		response.SendJSONResponse(w, res, http.StatusBadRequest)
		return
	}

	switch req.Command {
	case "start":
		d.handleStart(w, req)
	case "stop":
		d.handleStop(w, req)
	case "status":
		d.handleProjectStatus(w)
	case "health":
		d.handleHealthCheck(w, req)
	case "tool":
		d.handleToolCall(w, req)
	case "daemon-stop":
		res := response.BaseResponse{
			Success: true,
		}
		response.SendJSONResponse(w, res, http.StatusOK)

		// Small delay to let response send, then stop
		go func() {
			time.Sleep(100 * time.Millisecond)
			d.stopDaemon()
		}()
	case "list-tools":
		serverName := req.Name
		listToolResult, listToolsError := d.manager.ListTools(serverName)
		if listToolsError != nil {
			res := response.StartResponse{
				BaseResponse: response.BaseResponse{Success: false, Error: listToolsError.Error()},
			}
			response.SendJSONResponse(w, res, http.StatusInternalServerError)
			return
		}

		res := response.ListToolsResponse{
			BaseResponse: response.BaseResponse{Success: true},
			Result:       listToolResult,
		}
		response.SendJSONResponse(w, res, http.StatusOK)
		return
	case "orchestrate":
		if req.ToolSpec == "" {
			res := response.OrchestrateResponse{
				BaseResponse: response.BaseResponse{
					Success: false,
					Error:   "empty tool spec passed to orchestrate command",
				},
				Results: []manager.ToolResult{},
			}
			response.SendJSONResponse(w, res, http.StatusBadRequest)
			return
		}
		var orchestratorResults orchestrator.OrchestratorResults
		parsedToolSpecs, parseToolSpecsError := orchestrator.ParseToolSpecs(req.ToolSpec)
		if parseToolSpecsError != nil {
			res := response.OrchestrateResponse{
				BaseResponse: response.BaseResponse{Success: false, Error: parseToolSpecsError.Error()},
				Results:      []manager.ToolResult{},
			}
			response.SendJSONResponse(w, res, http.StatusInternalServerError)
			return
		}
		for _, spec := range parsedToolSpecs {
			validatedSpec, validateSpecError := d.validateOrchestrationSpec(spec)
			if validateSpecError != nil {
				res := response.OrchestrateResponse{
					BaseResponse: response.BaseResponse{Success: false, Error: validateSpecError.Error()},
					Results:      []manager.ToolResult{},
				}
				response.SendJSONResponse(w, res, http.StatusInternalServerError)
				return
			}

			toolResult, callToolError := d.manager.CallTool(validatedSpec.ServerName, validatedSpec.ToolName, validatedSpec.Parameters)
			if callToolError != nil {
				res := response.OrchestrateResponse{
					BaseResponse: response.BaseResponse{Success: false, Error: callToolError.Error()},
					Results:      []manager.ToolResult{},
				}
				response.SendJSONResponse(w, res, http.StatusInternalServerError)
				return
			}

			orchestratorResults.ToolsResults = append(orchestratorResults.ToolsResults, toolResult)
		}
		res := response.OrchestrateResponse{
			BaseResponse: response.BaseResponse{Success: true},
			Results:      orchestratorResults.ToolsResults,
		}
		response.SendJSONResponse(w, res, http.StatusOK)
		return
	default:
		res := response.BaseResponse{
			Success: false,
			Error:   fmt.Sprintf("Command %s is not configured", req.Command),
		}
		response.SendJSONResponse(w, res, http.StatusBadRequest)
	}
}
