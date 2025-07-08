# Tool Execution Planning - Phase 1.5

## ⚠️ Planning Document Status

**REQUIRES REVIEW**: This document contains comprehensive planning options that need to be walked through and confirmed before implementation. Key architectural decisions (HTTP endpoints, CLI syntax, parameter handling) should be discussed and approved rather than assumed.

## Overview

Planning document for implementing MCP tool execution using the persistent connections established in Phase 1.4. The daemon implementation is complete and working - now we need to leverage those persistent MCP connections for actual tool calls.

## Current Foundation ✅

### Working Infrastructure

- ✅ **HTTP daemon running**: Single binary with clean mode separation
- ✅ **Persistent MCP connection**: Weather server (PID 11464) running continuously
- ✅ **Manager integration**: Zero changes needed - existing methods work through HTTP
- ✅ **Type-safe responses**: Embedded struct pattern with union constraints
- ✅ **End-to-end communication**: CLI → HTTP → Manager → MCP server validated

### Available MCP Servers

**Weather Server** ✅ CONNECTED

- Location: `/workspaces/mcp-server-tutorial/`
- Tools: `get-weather-alerts`, `get-forecast`
- Status: Running persistently in daemon with complete handshake
- Connection: MCPConnection object stored in runningProjects map

**GitHub Server** ✅ READY

- Location: `/workspaces/github-mcp-server/`
- Tools: `get-repo-info`, `get-recent-commits`, `get-pull-requests`, `list-issues`, `search-code`
- Status: Configured and ready for daemon connection

## Tool Execution Architecture

### Design Principles

**Leverage Existing Patterns**: Use the same HTTP daemon architecture that's already working.

**Separate Tool Calls from Lifecycle**: Different HTTP endpoints for tool execution vs server management.

**Preserve Manager Abstraction**: Add tool execution methods to Manager, daemon just routes HTTP.

**Type Safety**: Extend the response system with tool-specific response types.

### HTTP Endpoint Design

**Current Endpoints (Working)**:

- `POST /` with `{"command": "start", "name": "weather-server"}` → Server lifecycle

**New Tool Execution Endpoints**:

- `POST /tool` with tool execution requests
- `POST /` with `{"command": "tool-call", ...}` → Unified endpoint approach

**Recommended Approach**: Extend existing unified endpoint with tool-call command.

### Tool Request Format

**JSON Structure**:

```json
{
  "command": "tool-call",
  "server": "weather-server",
  "tool": "get-forecast",
  "parameters": {
    "location": "El Paso, TX"
  }
}
```

**CLI Command Mapping**:

```bash
go run main.go weather get-forecast --location="El Paso, TX"
# Maps to JSON above
```

### Tool Response Format

**Extend Response Type System**:

```go
type ToolResponse struct {
    BaseResponse
    Server string      `json:"server,omitempty"`
    Tool   string      `json:"tool,omitempty"`
    Data   interface{} `json:"data,omitempty"`
}

// Add to union constraint
type DaemonResponse interface {
    ResponseInterface
    BaseResponse | StartResponse | StatusResponse | HealthResponse | ToolResponse
}
```

**CLI Output Format**:

```bash
# Success case
go run main.go weather get-forecast --location="El Paso, TX"
# ✅ Weather Forecast for El Paso, TX
# 🌡️  Temperature: 75°F
# ☀️  Conditions: Sunny
# 💨 Wind: 10 mph SW

# Error case
go run main.go weather get-forecast --location="Invalid"
# ❌ Tool Error: Invalid location specified
```

## Implementation Plan

### Phase 1.5.1: Basic Tool Execution

**Step 1: Extend Manager with Tool Execution**

- Add `CallTool(serverName, toolName string, parameters map[string]interface{}) (interface{}, error)` method
- Use existing MCPConnection objects from runningProjects map
- Implement MCP tool call protocol through persistent stdin/stdout

**Step 2: Extend Daemon HTTP Handler**

- Add "tool-call" case to existing switch statement in handleRequest
- Route to new Manager.CallTool method
- Return ToolResponse with proper error handling

**Step 3: Extend CLI Client**

- Add tool command parsing (weather, github subcommands)
- Map CLI arguments to tool request JSON
- Handle ToolResponse and format output

**Step 4: Test with Weather Server**

- Implement weather get-forecast command
- Validate tool execution through persistent connection
- Confirm response parsing and CLI output

### Phase 1.5.2: Multi-Tool Support

**Step 5: Add GitHub Server Connection**

- Start GitHub server through existing daemon start command
- Validate second persistent connection
- Test dual server operation

**Step 6: Implement GitHub Tools**

- Add github CLI commands (get-repo-info, get-commits)
- Extend parameter handling for different tool signatures
- Test multi-server tool execution

### Phase 1.5.3: Advanced Tool Features

**Step 7: Enhanced Parameter Handling**

- Complex parameter types (arrays, nested objects)
- Parameter validation and type conversion
- Default values and optional parameters

**Step 8: Result Formatting**

- Tool-specific output formatting
- JSON vs human-readable output options
- Error message enhancement

## MCP Tool Call Protocol

### JSON-RPC 2.0 Tool Request Format

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "method": "tools/call",
  "params": {
    "name": "get-forecast",
    "arguments": {
      "location": "El Paso, TX"
    }
  }
}
```

### Expected Response Format

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "result": {
    "content": [
      {
        "type": "text",
        "text": "Current weather in El Paso, TX: 75°F, Sunny"
      }
    ]
  }
}
```

### Manager Tool Execution Method

```go
func (m *Manager) CallTool(serverName, toolName string, parameters map[string]interface{}) (interface{}, error) {
    // Get existing connection
    connection, exists := m.runningProjects[serverName]
    if !exists {
        return nil, fmt.Errorf("server %s not running", serverName)
    }

    // Create MCP tool request
    request := MCPToolRequest{
        JSONRPC: "2.0",
        ID:      1,
        Method:  "tools/call",
        Params: MCPToolParams{
            Name:      toolName,
            Arguments: parameters,
        },
    }

    // Send through persistent connection
    // Parse response
    // Return tool result
}
```

## CLI Command Design

### Weather Commands

```bash
# Weather forecast
go run main.go weather get-forecast --location="El Paso, TX"
go run main.go weather get-forecast --location="Austin, TX" --units="metric"

# Weather alerts
go run main.go weather get-alerts --state="TX"
go run main.go weather get-alerts --state="CA" --severity="severe"
```

### GitHub Commands

```bash
# Repository information
go run main.go github get-repo-info --repo="owner/repo"

# Recent commits
go run main.go github get-commits --repo="owner/repo" --since="yesterday"
go run main.go github get-commits --repo="owner/repo" --since="2024-01-01" --limit=10

# Pull requests
go run main.go github get-pull-requests --repo="owner/repo" --state="open"

# Issues
go run main.go github list-issues --repo="owner/repo" --assignee="username"

# Code search
go run main.go github search-code --query="function" --repo="owner/repo"
```

### Multi-Server Workflows (Phase 1.5.3)

```bash
# Daily briefing
go run main.go daily-briefing --location="El Paso, TX" --repos="owner/repo1,owner/repo2"

# Project status
go run main.go project-status --repo="owner/repo"
# Weather + GitHub issues + recent commits + PR status
```

## CLI Argument Parsing Strategy

### Subcommand Structure with Flag Package

```go
// Handle weather subcommands
func handleWeatherCommands() {
    if len(os.Args) < 3 {
        fmt.Println("Usage: go run main.go weather <tool> [flags]")
        return
    }

    tool := os.Args[2]
    switch tool {
    case "get-forecast":
        handleWeatherForecast(os.Args[3:])
    case "get-alerts":
        handleWeatherAlerts(os.Args[3:])
    }
}

func handleWeatherForecast(args []string) {
    forecastFlag := flag.NewFlagSet("get-forecast", flag.ContinueOnError)
    location := forecastFlag.String("location", "", "Location for forecast")
    units := forecastFlag.String("units", "imperial", "Temperature units")

    forecastFlag.Parse(args)

    // Create tool request and send HTTP
}
```

### Parameter Type Handling

```go
// Convert CLI flags to tool parameters
func createToolParameters(tool string, flags map[string]string) map[string]interface{} {
    parameters := make(map[string]interface{})

    switch tool {
    case "get-forecast":
        parameters["location"] = flags["location"]
        if units := flags["units"]; units != "" {
            parameters["units"] = units
        }
    case "get-commits":
        parameters["repo"] = flags["repo"]
        parameters["since"] = flags["since"]
        if limit := flags["limit"]; limit != "" {
            if limitInt, err := strconv.Atoi(limit); err == nil {
                parameters["limit"] = limitInt
            }
        }
    }

    return parameters
}
```

## Error Handling Strategy

### Error Categories

**Connection Errors**: Server not running, connection lost

```bash
go run main.go weather get-forecast --location="TX"
# ❌ Error: weather-server not running - start with 'go run main.go start --name=weather-server'
```

**Tool Errors**: Invalid tool name, missing parameters

```bash
go run main.go weather invalid-tool
# ❌ Error: tool 'invalid-tool' not available on weather-server
```

**Parameter Errors**: Invalid parameters, type mismatches

```bash
go run main.go weather get-forecast
# ❌ Error: required parameter 'location' missing
```

**MCP Protocol Errors**: Server-side tool execution failures

```bash
go run main.go weather get-forecast --location="InvalidLocation"
# ❌ Tool Error: Weather service could not find location 'InvalidLocation'
```

### Error Response Handling

```go
type ToolResponse struct {
    BaseResponse
    Server    string      `json:"server,omitempty"`
    Tool      string      `json:"tool,omitempty"`
    Data      interface{} `json:"data,omitempty"`
    ErrorType string      `json:"error_type,omitempty"` // "connection", "tool", "parameter", "mcp"
}

// CLI error display
func displayToolResponse(response ToolResponse) {
    if response.Success {
        fmt.Printf("✅ %s\n", formatToolData(response.Tool, response.Data))
    } else {
        switch response.ErrorType {
        case "connection":
            fmt.Printf("🔌 Connection Error: %s\n", response.Error)
        case "tool":
            fmt.Printf("🔧 Tool Error: %s\n", response.Error)
        case "parameter":
            fmt.Printf("⚙️  Parameter Error: %s\n", response.Error)
        default:
            fmt.Printf("❌ Error: %s\n", response.Error)
        }
    }
}
```

## Testing Strategy

### Phase 1.5.1 Testing (Basic Tool Execution)

1. **Weather server connection**: Verify persistent connection maintained
2. **Single tool call**: get-forecast with valid location
3. **Error handling**: Invalid location, missing parameters
4. **Response formatting**: Human-readable weather output

### Phase 1.5.2 Testing (Multi-Server)

1. **Dual server startup**: Weather + GitHub running simultaneously
2. **Cross-server tool calls**: Weather forecast + GitHub repo info
3. **Connection isolation**: Ensure tools route to correct servers
4. **State management**: Multiple MCPConnection objects in daemon

### Phase 1.5.3 Testing (Advanced Features)

1. **Complex parameters**: Arrays, nested objects, optional fields
2. **Multi-step workflows**: Chained tool calls with data flow
3. **Error recovery**: Handle temporary server failures
4. **Performance**: Response times with persistent connections

## Success Criteria

### Phase 1.5.1 Complete

- [ ] **Weather tools working**: get-forecast and get-alerts through persistent connection
- [ ] **Manager tool execution**: CallTool method implemented and tested
- [ ] **HTTP endpoint extended**: tool-call command routing correctly
- [ ] **CLI tool commands**: weather subcommands with flag parsing
- [ ] **Response formatting**: Clean, user-friendly tool output

### Phase 1.5.2 Complete

- [ ] **GitHub server connected**: Second persistent MCP connection established
- [ ] **Multi-server tool execution**: Both weather and GitHub tools working
- [ ] **Parameter handling**: Different tool signatures supported
- [ ] **State management**: Multiple MCPConnection objects maintained
- [ ] **Error isolation**: Server-specific error handling

### Phase 1.5.3 Complete

- [ ] **Advanced parameter types**: Complex arguments supported
- [ ] **Enhanced formatting**: Tool-specific output formatting
- [ ] **Multi-server workflows**: Coordinated operations across servers
- [ ] **Production error handling**: Comprehensive error categories and recovery
- [ ] **Performance validation**: Persistent connection benefits measured

## Future Enhancements (Post Phase 1.5)

### Advanced Workflows

- **Chained tool calls**: Use output from one tool as input to another
- **Conditional execution**: Tool calls based on previous results
- **Parallel execution**: Simultaneous tool calls across servers
- **Data aggregation**: Combine results from multiple tools

### Configuration and Customization

- **Tool aliases**: Custom command names for frequently used tools
- **Default parameters**: Pre-configured values for common use cases
- **Output templates**: Customizable formatting for tool results
- **Workflow scripts**: Saved sequences of tool calls

### Monitoring and Observability

- **Tool execution metrics**: Response times, success rates, error patterns
- **Connection health**: Real-time status of MCP server connections
- **Usage analytics**: Most used tools and parameter patterns
- **Debug mode**: Detailed logging of MCP protocol communication

The tool execution implementation leverages the solid foundation of persistent MCP connections established in Phase 1.4, extending the proven HTTP daemon architecture to enable actual developer productivity workflows through the `dev-assistant` CLI.
