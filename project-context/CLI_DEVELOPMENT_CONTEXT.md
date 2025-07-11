# CLI Development Context

## Development Environment

- **Location**: `/users/viet/mcp-client-cli/`
- **Working Implementation**: `/users/viet/mcp-client-cli/examples/03-dev-assistant/`
- **Existing servers**:
  - Weather: `/workspaces/mcp-server-tutorial/` ✅ Running persistently with multi-tool execution working
  - GitHub: `/workspaces/github-mcp-server/` ✅ Ready for daemon integration

## Current Status - Multi-Tool Weather Implementation Complete ✅

### Working Architecture

```
CLI Process                    Daemon Process (HTTP Server)
-----------                    ---------------------------
Parse flags       ──HTTP──>    Receive JSON requests
Create JSON                    Route to Manager methods
Send POST                      Manager calls MCP servers
Parse response   <──HTTP──     Return JSON responses
Display results               (Persistent MCP connections maintained)
Exit
```

### Verified End-to-End Multi-Tool Execution ✅

```bash
# Terminal 1: Daemon running continuously
go run main.go daemon start
# Starting daemon on port :8080...

# Terminal 2: Weather forecasts working perfectly
go run main.go tool weather get-forecast --latitude=31.7619 --longitude=-106.485
# ✅ Forecast for 31.7619, -106.485:
# This Afternoon: Temperature: 98°F, Wind: 6 mph ESE, Sunny
# [Full El Paso weather forecast displayed...]

# Terminal 2: Weather alerts working perfectly
go run main.go tool weather get-alerts --state="TX"
# ✅ Weather alerts for Texas displayed with current alert information
```

## CLI Design Philosophy

### User Experience First ✅ ACHIEVED

- **Natural command syntax**: `go run main.go tool weather get-forecast --latitude=31.7619 --longitude=-106.485`
- **Seamless integration**: HTTP communication transparent to users
- **Persistent connections**: Servers stay running between CLI invocations
- **Professional error handling**: Structured responses with clear success/failure
- **Real data retrieval**: Actual weather data from weather APIs for both forecast and alerts

### Multi-Server Coordination ✅ FOUNDATION READY

- **Single daemon manages multiple servers**: Architecture supports weather + GitHub simultaneously
- **Unified CLI interface**: Same command patterns for different MCP servers
- **State management**: Daemon tracks running servers and connection health
- **Multi-tool execution proven**: Real MCP protocol communication working for multiple weather tools

### Performance Focused ✅ VALIDATED

- **Fast startup**: CLI commands execute quickly through HTTP requests
- **Efficient execution**: No repeated MCP handshakes - connections persist
- **Resource optimization**: Daemon maintains connections, CLI processes exit cleanly
- **Large response handling**: 8192-byte buffers handle full weather forecast data and alerts

## Command Structure (Current Implementation)

### Daemon Lifecycle Commands ✅ WORKING

```bash
# Start persistent daemon
go run main.go daemon start                    # ✅ HTTP server on :8080

# Stop daemon (graceful shutdown - Phase 1.7)
go run main.go daemon stop                     # 🔄 Future implementation
```

### MCP Server Management ✅ WORKING

```bash
# Start MCP server with persistent connection
go run main.go start --name=weather            # ✅ Working - Weather server connected

# Check server status
go run main.go status                          # 🔄 Ready to implement

# Stop MCP server gracefully
go run main.go stop --name=weather             # 🔄 Ready to implement

# Health check all servers
go run main.go health --timeout=5s             # 🔄 Ready to implement

# Add new server to configuration
go run main.go add --name=proj --path=/path --type=mcp-server  # 🔄 Ready to implement
```

### Tool Execution Commands ✅ WORKING

```bash
# Weather tools through persistent connection
go run main.go tool weather get-forecast --latitude=31.7619 --longitude=-106.485
# ✅ Returns full El Paso weather forecast with 14-day outlook

go run main.go tool weather get-alerts --state="TX"
# ✅ Returns current weather alerts for Texas state

# GitHub tools through daemon (Phase 1.7 - Next Implementation)
go run main.go tool github get-repo-info --repo="owner/repo"
go run main.go tool github get-commits --repo="owner/repo" --since="yesterday"
go run main.go tool github search-code --query="function" --repo="owner/repo"

# Multi-server workflows (Phase 1.7 - Future)
go run main.go daily-briefing                  # Weather + GitHub status
go run main.go research --topic="Go generics"  # GitHub search + analysis
```

### Advanced Orchestration (Phase 1.8 - Future)

```bash
# Complex workflows
go run main.go morning-routine                 # Weather + calendar + GitHub
go run main.go project-status --repo="owner/repo"  # Issues + PRs + commits
go run main.go travel-brief --destination="Austin"  # Weather + maps + events
```

## Implementation Architecture

### Single Binary Design ✅ WORKING

```go
// main.go routes between daemon and CLI modes
func main() {
    if os.Args[1] == "daemon" {
        // Start HTTP server wrapping Manager
        daemon.StartDaemon(manager)
    } else {
        // Send HTTP requests to daemon
        cli.HandleClient()
    }
}
```

### HTTP Communication Protocol ✅ VALIDATED

**Tool Execution Request Format:**

```json
{
  "command": "tool",
  "name": "weather",
  "tool": "get-forecast",
  "params": {
    "latitude": 31.7619,
    "longitude": -106.485
  }
}
```

**Tool Execution Response Format:**

```json
{
  "success": true,
  "result": {
    "content": [
      {
        "type": "text",
        "text": "Forecast for 31.7619, -106.485:\n\nThis Afternoon:\nTemperature: 98°F..."
      }
    ],
    "isError": false
  }
}
```

**MCP Protocol Integration:**

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "method": "tools/call",
  "params": {
    "name": "get-forecast",
    "arguments": {
      "latitude": 31.7619,
      "longitude": -106.485
    }
  }
}
```

### Type-Safe Response System ✅ IMPLEMENTED

```go
// Embedded struct pattern with method promotion
type BaseResponse struct {
    Success bool   `json:"success"`
    Error   string `json:"error,omitempty"`
}

type ToolResponse struct {
    BaseResponse
    Result ToolResult `json:"result,omitempty"`
}

// Union constraint for compile-time safety
type DaemonResponse interface {
    ResponseInterface
    BaseResponse | StartResponse | StatusResponse | ToolResponse
}
```

## User Experience Goals

### Natural Command Flow ✅ ACHIEVED

1. **Start daemon once**: `go run main.go daemon start`
2. **Use CLI normally**:
   - `go run main.go tool weather get-forecast --latitude=31.7619 --longitude=-106.485`
   - `go run main.go tool weather get-alerts --state="TX"`
3. **Persistent state**: Weather server stays running, no repeated setup
4. **Immediate results**: Full weather data displayed instantly for both tools
5. **Clean exit**: CLI processes exit immediately after displaying results

### Error Handling Excellence ✅ WORKING

```bash
# Clear success indicators for both tools
go run main.go tool weather get-forecast --latitude=31.7619 --longitude=-106.485
# ✅ Forecast for 31.7619, -106.485: [weather data...]

go run main.go tool weather get-alerts --state="TX"
# ✅ Weather alerts for Texas: [alert data...]

# Helpful error messages
go run main.go start --name=nonexistent
# ❌ Error: project with name 'nonexistent' does not exist

# Graceful daemon error handling
go run main.go tool weather get-forecast  # (daemon not running)
# ❌ Error: connection refused - is daemon running?
```

### Professional CLI Patterns ✅ ESTABLISHED

- **Flag consistency**: `--latitude`, `--longitude`, `--state`, `--name`, `--path`, `--type` across commands
- **Status symbols**: ✅ for success, ❌ for errors
- **Contextual help**: Clear usage messages for invalid commands
- **Resource cleanup**: HTTP connections properly closed
- **Type conversion**: String flags to appropriate parameter types (float64 for coordinates, string for state)

## Development Phases

### Phase 1.4: Daemon Implementation ✅ COMPLETE

- ✅ **HTTP server architecture**: Single binary with mode routing
- ✅ **End-to-end communication**: CLI → HTTP → Manager → MCP server
- ✅ **Persistent connections**: Weather server running continuously
- ✅ **Type-safe responses**: Embedded struct pattern with union constraints
- ✅ **Real MCP integration**: Complete handshake with weather server

### Phase 1.5: Tool Execution ✅ COMPLETE

- ✅ **Tool execution endpoints**: HTTP routes for MCP tool calls working
- ✅ **Weather tools**: get-forecast working with real El Paso data
- ✅ **Parameter handling**: Type conversion from CLI flags to MCP parameters
- ✅ **Response formatting**: Clean CLI output for tool results
- ✅ **MCP protocol compliance**: JSON-RPC 2.0 with proper lowercase field names
- ✅ **JSON marshaling**: Proper struct-to-JSON conversion with tags
- ✅ **Large response handling**: 8192-byte buffers for full weather forecasts

### Phase 1.6: Multi-Tool Implementation ✅ COMPLETE

- ✅ **Additional weather tools**: get-alerts functionality working with state parameters
- ✅ **Parameter validation patterns**: Extracted validation functions for both tools
- ✅ **Enhanced error handling**: Proper status codes for validation vs execution errors
- ✅ **Code organization**: Helper functions for consistent response handling
- ✅ **Multi-tool architecture**: Scalable patterns for adding new tools

### Phase 1.7: Advanced Features (CURRENT PHASE)

- [ ] **Tool discovery implementation**: Dynamic tool validation via MCP tools/list method
- [ ] **GitHub server integration**: Second MCP server for multi-server validation
- [ ] **Enhanced parameter validation**: Tool discovery for dynamic validation
- [ ] **Production features**: Graceful shutdown, connection recovery, health monitoring

### Phase 1.8: Production Readiness (NEXT PHASE)

- [ ] **Graceful shutdown**: Proper MCP connection cleanup on daemon exit
- [ ] **Connection recovery**: Handle MCP server crashes and reconnection
- [ ] **Enhanced status**: Real-time server health and connection monitoring
- [ ] **Advanced workflows**: Multi-server orchestration and complex operations

### Phase 1.9: CLI Framework Migration (FUTURE)

- [ ] **Cobra integration**: Enhanced subcommand structure while preserving HTTP
- [ ] **Command completion**: Shell completion for commands and flags
- [ ] **Advanced help**: Nested help system and usage examples
- [ ] **User experience polish**: Professional CLI conventions and features

## Technical Patterns

### Flag Package Mastery ✅ WORKING

```go
// Consistent flag patterns across commands and tools
forecastFlag := flag.NewFlagSet("get-forecast", flag.ContinueOnError)
latitude := forecastFlag.Float64("latitude", 0, "location in latitude for weather forecast")
longitude := forecastFlag.Float64("longitude", 0, "location in longitude for weather forecast")

alertsFlag := flag.NewFlagSet("get-alerts", flag.ContinueOnError)
state := alertsFlag.String("state", "", "US state code for weather alerts")

// Type conversion for MCP parameters
lat := *latitude  // Already float64 from flag parsing
lng := *longitude // Already float64 from flag parsing
stateCode := *state // Already string from flag parsing
```

### HTTP Client Patterns ✅ VALIDATED

```go
// Clean HTTP communication with tool parameters for both tools
forecastRequest := map[string]interface{}{
    "command": "tool",
    "name":    "weather",
    "tool":    "get-forecast",
    "params": map[string]interface{}{
        "latitude":  lat,
        "longitude": lng,
    },
}

alertsRequest := map[string]interface{}{
    "command": "tool",
    "name":    "weather",
    "tool":    "get-alerts",
    "params": map[string]interface{}{
        "state": stateCode,
    },
}

jsonData, _ := json.Marshal(request)
resp, err := http.Post("http://localhost:8080", "application/json", bytes.NewReader(jsonData))

// Type-safe response handling
var toolResponse ToolResponse
json.NewDecoder(resp.Body).Decode(&toolResponse)

// User-friendly output
if toolResponse.Success {
    for _, c := range toolResponse.Result.Content {
        fmt.Printf("✅ %s\n", c.Text)
    }
} else {
    fmt.Printf("❌ Error: %s\n", toolResponse.Error)
}
```

### Manager Integration ✅ PRESERVED AND ENHANCED

```go
// Daemon routes HTTP requests to Manager with multi-tool execution
switch req.Command {
case "start":
    err := d.manager.StartProject(req.Name)
case "tool":
    // Multi-tool routing based on tool name
    switch req.Tool {
    case "get-forecast":
        params, err := validateForecastParams(req)
        result, err := d.manager.CallTool("weather", req.Tool, params)
    case "get-alerts":
        params, err := validateWeatherAlertParams(req)
        result, err := d.manager.CallTool("weather", req.Tool, params)
    }
}
```

### MCP Protocol Implementation ✅ WORKING WITH MULTIPLE TOOLS

```go
// Proper JSON-RPC 2.0 with struct marshaling for both tools
type MCPToolRequest struct {
    JSONRPC string        `json:"jsonrpc"`
    Id      int           `json:"id"`
    Method  string        `json:"method"`
    Params  MCPToolParams `json:"params"`
}

// Type-safe parameter handling for multiple weather tools
func (m *Manager) CallTool(serverName, toolName string, params ToolParameter) (ToolResult, error) {
    mcpRequest := getMCPToolRequest(toolName, params)
    requestBytes, _ := json.Marshal(mcpRequest)

    // Send to persistent MCP connection
    _, err := connection.Stdin.Write(requestBytes)

    // Parse response with larger buffer for both forecast and alert data
    buffer := make([]byte, 8192)
    n, _ := connection.Stdout.Read(buffer)

    var response MCPToolResponse
    json.Unmarshal(buffer[:n], &response)

    return response.Result, nil
}
```

### Parameter Validation Patterns ✅ IMPLEMENTED

```go
// Extracted validation functions for each tool type
func validateForecastParams(req DaemonRequest) (manager.WeatherForecastParams, error) {
    latitude, ok := req.Parameters["latitude"].(float64)
    if !ok {
        return manager.WeatherForecastParams{}, fmt.Errorf("latitude missing or invalid type")
    }

    longitude, ok := req.Parameters["longitude"].(float64)
    if !ok {
        return manager.WeatherForecastParams{}, fmt.Errorf("longitude missing or invalid type")
    }

    // Additional validation through shared validation package
    if err := validation.ValidateGetForecastParams(latitude, longitude); err != nil {
        return manager.WeatherForecastParams{}, err
    }

    return manager.WeatherForecastParams{Latitude: latitude, Longitude: longitude}, nil
}

func validateWeatherAlertParams(req DaemonRequest) (manager.WeatherAlertParams, error) {
    state, ok := req.Parameters["state"].(string)
    if !ok {
        return manager.WeatherAlertParams{}, fmt.Errorf("state missing or invalid type")
    }

    return manager.WeatherAlertParams{State: state}, nil
}
```

### HTTP Response Helper Patterns ✅ IMPLEMENTED

```go
// Helper functions for consistent response handling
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

// Usage pattern for both tools
params, err := validateForecastParams(req)
if err != nil {
    d.sendToolError(w, err, http.StatusBadRequest)
    return
}

result, err := d.manager.CallTool(serverName, req.Tool, params)
if err != nil {
    d.sendToolError(w, err, http.StatusInternalServerError)
    return
}

d.sendToolSuccess(w, result)
```

## Real-World Usage Examples

### Daily Developer Workflow (Current Capability)

```bash
# Morning setup (once)
go run main.go daemon start
# Starting daemon on port :8080...

# Check weather before commute
go run main.go tool weather get-forecast --latitude=31.7619 --longitude=-106.485
# ✅ Forecast for 31.7619, -106.485:
# This Afternoon: Temperature: 98°F, Wind: 6 mph ESE, Sunny
# Tonight: Temperature: 77°F, Wind: 8 mph ESE, Mostly Clear
# [14-day detailed forecast...]

# Check for weather alerts
go run main.go tool weather get-alerts --state="TX"
# ✅ Weather alerts for Texas:
# [Current weather alerts or "No active alerts"]

# Phase 1.7 - GitHub integration coming next
go run main.go tool github get-commits --repo="myteam/project" --since="yesterday"
# 🔧 3 new commits, 2 PRs updated

# End of day - daemon keeps running with persistent connections
```

### Development Workflow (Current Working State)

```bash
# Terminal 1: Start daemon
go run main.go daemon start
# Starting daemon on port :8080...
# Weather server connected and ready

# Terminal 2: Execute weather tools
go run main.go tool weather get-forecast --latitude=31.7619 --longitude=-106.485
# ✅ [Full El Paso weather forecast displayed]

go run main.go tool weather get-alerts --state="TX"
# ✅ [Texas weather alerts displayed]

# Daemon logs show successful MCP communication for both tools:
# Server weather calling tool get-forecast
# Sending tool call request {"jsonrpc":"2.0","id":1,"method":"tools/call"...}
# Received 1416 bytes: {"result":{"content":[{"type":"text","text":"Forecast...

# Server weather calling tool get-alerts
# Sending tool call request {"jsonrpc":"2.0","id":2,"method":"tools/call"...}
# Received 892 bytes: {"result":{"content":[{"type":"text","text":"Alerts...

# CLI and daemon continue running independently
```

## Future CLI Enhancements

### Subcommand Structure (Phase 1.9 - Cobra)

```bash
# Enhanced command organization
./dev-assistant server start weather
./dev-assistant server stop weather
./dev-assistant server status

./dev-assistant weather forecast --latitude=31.7619 --longitude=-106.485
./dev-assistant weather alerts --state="TX"

./dev-assistant github repo-info --repo="owner/repo"
./dev-assistant github commits --repo="owner/repo" --since="yesterday"

./dev-assistant daemon start
./dev-assistant daemon stop
./dev-assistant daemon status
```

### Advanced Features (Phase 1.9)

- **Command completion**: Tab completion for commands, flags, and values
- **Configuration profiles**: Different server configurations for dev/prod
- **Interactive mode**: Prompt-driven command building
- **Output formatting**: JSON, table, or plain text output options
- **Verbose logging**: Debug information and detailed operation logs

## Success Metrics

### Phase 1.4 Complete ✅

- ✅ **Daemon HTTP wrapper**: CLI commands work through HTTP to Manager
- ✅ **Persistent connections**: MCP servers survive CLI process exit
- ✅ **End-to-end validation**: Complete CLI → HTTP → Manager → MCP flow
- ✅ **Type-safe communication**: Structured request/response with error handling
- ✅ **Professional UX**: Clear success/error indicators and helpful messages

### Phase 1.5 Complete ✅

- ✅ **Weather tools working**: get-forecast returning real El Paso weather data
- ✅ **Parameter handling**: String flags converted to appropriate MCP parameter types
- ✅ **MCP protocol compliance**: JSON-RPC 2.0 with lowercase field names
- ✅ **Response processing**: Full weather forecast parsed and displayed
- ✅ **JSON marshaling**: Proper struct-to-JSON conversion with validation
- ✅ **Large response handling**: 8192-byte buffers for complete tool responses
- ✅ **End-to-end tool execution**: Complete CLI → HTTP → Manager → MCP → Weather API flow

### Phase 1.6 Complete ✅

- ✅ **Multi-tool implementation**: Both get-forecast and get-alerts working
- ✅ **Parameter validation patterns**: Extracted validation functions for scalability
- ✅ **Enhanced error handling**: Proper HTTP status codes for different error types
- ✅ **Code organization**: Helper functions for consistent response handling
- ✅ **Scalable architecture**: Patterns proven for adding additional tools

### Phase 1.7 Target (Advanced Features)

- [ ] **Tool discovery working**: Dynamic tool validation via tools/list method
- [ ] **GitHub tools working**: Repository operations through daemon
- [ ] **Multi-server support**: Both weather and GitHub running simultaneously
- [ ] **Enhanced validation**: Server-driven parameter validation
- [ ] **Complex workflows**: Multi-server orchestration patterns

### Phase 1.8 Target (Production Ready)

- [ ] **Operational excellence**: Graceful shutdown, recovery, monitoring
- [ ] **Advanced workflows**: Multi-server orchestration and complex operations
- [ ] **Configuration management**: Enhanced server and tool parameter handling
- [ ] **Error recovery**: Robust handling of server failures and network issues

## Key Technical Lessons Learned

### MCP Protocol Implementation

- **JSON field names must be lowercase** for MCP specification compliance
- **JSON marshaling with struct tags** more reliable than string formatting
- **Type conversion required** between CLI flags (strings/numbers) and MCP parameters
- **Larger buffers needed** for real-world tool responses (8192+ bytes)
- **Multiple tools work seamlessly** through same persistent connection

### HTTP Daemon Architecture

- **Single binary design** scales well for multiple tool execution
- **Persistent connections** eliminate handshake overhead for all tool calls
- **Type-safe response system** prevents runtime errors across tools
- **Request routing** easily extensible for multiple server types and tools

### Multi-Tool Patterns

- **Parameter validation extraction** creates reusable, testable functions
- **HTTP response helpers** reduce boilerplate while maintaining flexibility
- **Consistent error status codes** improve API usability and debugging
- **Tool-specific validation** allows appropriate parameter types per tool

### CLI Integration Patterns

- **Flag parsing to HTTP requests** provides clean separation across tools
- **Error handling at multiple layers** ensures good user experience for all tools
- **Response formatting** makes technical data user-friendly consistently
- **Professional CLI conventions** improve developer adoption across tool types

## Working vs Non-Working Status

### Confirmed Working ✅

- HTTP daemon startup and CLI communication
- Weather server MCP handshake and persistent connection
- Multi-tool execution: get-forecast and get-alerts returning real weather data
- Type conversion from CLI flags to MCP parameters for both tools
- JSON marshaling with proper MCP protocol compliance
- Parameter validation with extracted functions
- Error handling with appropriate HTTP status codes

### Ready to Implement

- Tool discovery via tools/list method for dynamic validation
- GitHub server integration with same multi-tool patterns
- Enhanced parameter validation and user experience
- Production features (graceful shutdown, connection recovery)

### Future Considerations

- Multi-server coordination with GitHub integration
- CLI framework migration to Cobra (for enhanced UX)
- Advanced workflows and complex tool orchestration

## Next Session Priorities

1. **Tool discovery implementation** - Dynamic tool validation using MCP tools/list
2. **GitHub server integration** - Second MCP server to validate multi-server architecture
3. **Production features** - Graceful shutdown and connection recovery
4. **User experience polish** - Better error messages and parameter handling

**Multi-tool foundation is solid** - architecture proven with working weather tools (forecast and alerts). Ready for advanced features and additional server integration.

The CLI development has successfully evolved from basic daemon architecture to working multi-tool execution with clean, scalable patterns. The foundation is proven solid for implementing tool discovery, GitHub integration, and building toward a production-ready developer productivity tool.
