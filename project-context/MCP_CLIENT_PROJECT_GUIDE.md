# MCP CLI Client Development Guide

## Project Overview

Building a Go-based CLI client that orchestrates existing MCP servers for developer productivity.

## Current Status

- **Phase**: 1.3 Complete (Example 1 ✅ → Example 2 ✅ → Example 3 ✅) - Ready for Persistent Connections
- **Goal**: `dev-assistant` command-line tool
- **Target servers**: Weather server, GitHub server
- **Development Environment**: ✅ Fully functional with Go 1.23

## Progress Tracking

### Phase 1.0: Go Language Fundamentals ✅ COMPLETE

- ✅ Understand Go syntax and basic types
- ✅ Learn Go error handling patterns (`if err != nil`)
- ✅ Understand Go modules and package system
- ✅ Create simple "Hello World" and basic CLI programs
- ✅ Learn Go development workflow (go run, go build, go mod)

### Phase 1.1: Development Environment Setup ✅ COMPLETE

- ✅ Set up dev container with Go development environment
- ✅ Initialize basic Go project structure
- ✅ Understand go.mod and dependency management
- ✅ Verify Go tooling works in dev container

### Phase 1.2: Go CLI Basics with Flag Package ✅ COMPLETE

- ✅ **Example 1**: MCP server tester with mixed flag approaches ✅ COMPLETE
- ✅ **Example 2**: CLI structure and workspace manager - COMPLETE
- ✅ **Pattern graduation**: All patterns moved to `internal/` packages for reuse

### Phase 1.3: Real MCP Integration ✅ COMPLETE

- ✅ **Example 3**: Dev-assistant prototype with real MCP servers - COMPLETE
- ✅ **Pattern graduation**: Workspace manager patterns successfully applied to MCP context
- ✅ **Helper function extraction**: StartServer and InitializeServer reusable components
- ✅ **MCP protocol mastery**: Complete handshake sequence with structured error handling
- ✅ **Dev container integration**: Real MCP servers mounted and accessible
- 🔄 **Persistent connections**: Ready to implement using established helpers

## Technical Accomplishments

### MCP Protocol Implementation

**Helper Functions for MCP Protocol**:

```go
// Core connection structure
type MCPConnection struct {
    Cmd    *exec.Cmd
    Stdin  io.WriteCloser
    Stdout io.ReadCloser
}

// Structured error handling
type MCPError struct {
    Code    int             `json:"code"`
    Message string          `json:"message"`
    Data    json.RawMessage `json:"data,omitempty"`
}

type Response struct {
    JSONRPC string      `json:"jsonrpc"`
    ID      interface{} `json:"id"`
    Result  interface{} `json:"result,omitempty"`
    Error   *MCPError   `json:"error,omitempty"`
}

// Process and pipe setup
func StartServer(project config.Project, logger *log.Logger) (MCPConnection, error)

// MCP protocol handshake
func InitializeServer(connection MCPConnection, logger *log.Logger) error
```

## Learning Objectives (Updated)

- ✅ Go fundamentals and error handling mastered
- ✅ Multi-file package structure working
- ✅ Advanced data types (arrays, slices, maps) and memory safety patterns
- ✅ **CLI flag package fundamentals** (Example 1 complete)
- ✅ **Flag declaration patterns** (pointer return vs variable binding comparison)
- ✅ **Professional CLI validation** (required flags, conditional logic, error handling)
- ✅ **Process management patterns** (exec.Command, signals, lifecycle, cleanup)
- ✅ **Advanced map operations** (initialization, existence checking, state tracking)
- ✅ **Constructor and method design patterns** (proper initialization, error-first APIs)
- ✅ **Manager-based architecture** (composition over inheritance)
- ✅ **Complete command layer patterns** (NewFlagSet isolation, explicit error handling, consistent structure)
- ✅ **Configuration persistence** (SaveConfig with copy-modify-save pattern)
- ✅ **Memory management** (shallow/deep copying, garbage collection understanding)
- ✅ **Main.go integration** (command routing and Manager coordination for complete Example 2)
- ✅ **Helper function design** (reusable components for process and protocol management)
- ✅ **MCP protocol implementation** (complete initialize/initialized handshake sequence)
- ✅ **Structured error handling** (MCPError struct with JSON-RPC 2.0 compliance)
- ✅ **Real MCP server integration** (patterns applied to actual production environment)
- ✅ **Pattern graduation success** (workspace manager → dev-assistant translation)
- 🔄 **Persistent connection implementation** (maintaining MCP connections for operation phase)
- [ ] CLI argument parsing progression (flag → cobra)
- [ ] MCP tool execution (using persistent connections)
- [ ] Multi-server orchestration patterns
- [ ] Cross-language MCP integration

## Next Session Priorities

### Immediate Actions (Persistent Connections)

1. **Modify StartProject to use helpers** - Replace current implementation with StartServer and InitializeServer calls
2. **Update connection storage** - Change runningProjects map to store MCPConnection objects instead of *exec.Cmd
3. **Test persistent workflow** - Verify servers stay running after start

### After Persistent Connections

1. **Tool execution implementation** - MCP protocol communication using persistent connections
2. **Multi-server coordination** - Status across multiple servers
3. **Cobra framework research** - Migration from flag package

### Success Metrics for Phase 1.3

- ✅ **Example 1**: Flag package patterns mastered with working MCP tester
- ✅ **Example 2**: Complete workspace manager with all command handlers and SaveConfig
- ✅ **Example 3**: Real MCP integration with helper functions and protocol mastery
- ✅ **Pattern graduation**: Workspace manager → dev-assistant successful translation
- ✅ **Helper functions**: StartServer and InitializeServer working and reusable
- ✅ **MCP protocol compliance**: Structured error handling with MCPError struct
- 🔄 **Persistent connections**: Ready to implement using established helpers

### Success Metrics for Persistent Connections

- [ ] **StartProject uses helpers**: Replace current implementation with StartServer + InitializeServer
- [ ] **Connection persistence**: Servers stay running in operation phase after start
- [ ] **Updated storage**: runningProjects map stores MCPConnection objects
- [ ] **Proper lifecycle**: Start → verify running → health check → stop workflow

## Key Technical Patterns Learned

### MCP Protocol Patterns (Example 3)

**Helper Function Design**:
- **StartServer**: Process creation and pipe setup - reusable for health checks and persistent connections
- **InitializeServer**: MCP handshake sequence - complete initialize/initialized flow
- **Separation of concerns**: Process lifecycle vs protocol implementation
- **Error propagation**: Clean error handling with context preservation

**Structured Error Handling**:
- **MCPError struct**: Proper JSON-RPC 2.0 error representation with code, message, and optional data
- **Response parsing**: Type-safe handling of MCP server responses
- **Protocol compliance**: Single-line JSON format for stdio transport
- **Error context preservation**: Detailed error information for debugging

**Connection Management**:
- **MCPConnection struct**: Encapsulates process, stdin, and stdout for complete connection lifecycle
- **Resource bundling**: All connection components grouped for proper cleanup
- **Reusable design**: Same struct works for health checks and persistent connections

## Development Environment Status

- ✅ Go 1.23 installed and working
- ✅ VS Code Go extension functional
- ✅ Package imports and cross-package function calls working
- ✅ Error handling and printf formatting mastered
- ✅ Advanced Go data types and slice operations mastered
- ✅ Project structure follows Go conventions
- ✅ **Flag package fundamentals mastered** with working examples
- ✅ **CLI validation patterns established** for professional user experience
- ✅ **Mixed development approaches tested** (pointer vs variable binding)
- ✅ **Process management mastery** with exec.Command and signal handling
- ✅ **Advanced map operations** with proper initialization and state tracking
- ✅ **Constructor pattern implementation** for complex type initialization
- ✅ **Method design pattern mastery** with Go architectural best practices
- ✅ **Complete command layer implementation** with consistent patterns and explicit error handling
- ✅ **Configuration persistence** with SaveConfig and copy-modify-save pattern
- ✅ **Memory management understanding** for Go applications
- ✅ **Helper function design** for reusable components
- ✅ **MCP protocol implementation** with structured error handling
- ✅ **Real MCP server integration** with dev container setup

## Real-World Application Context

### MCP Integration Preparation

**Example 1 directly prepares for MCP client development**:

- **Server identification**: `-server="weather"` vs `-server="github"`
- **Tool specification**: `-tool="get-forecast"` vs `-tool="get-repo-info"`
- **Parameter passing**: Server-specific arguments (location, repo, timeout)
- **Validation logic**: Ensuring proper input for different MCP server types
- **Error handling**: Professional CLI user experience for MCP operations

**Example 2 patterns ready for Example 3 MCP client**:

- **Workspace manager** → **MCP server manager** (same Manager coordination patterns)
- **Project lifecycle** → **Server connection management** (same state tracking)
- **Health checking** → **Server connectivity verification** (same protocol patterns)
- **Process tracking** → **Connection state management** (same map operations)
- **Configuration management** → **Server credentials and endpoints** (same YAML patterns)
- **Error categorization** → **User vs system vs network errors** (same error-first design)
- **Command patterns** → **MCP tool execution** (same NewFlagSet isolation and explicit error handling)
- **Configuration persistence** → **Server state management** (same copy-modify-save pattern)

**Example 3 patterns ready for persistent connections**:

- **Helper functions** → **Reusable connection management** (StartServer, InitializeServer)
- **Structured error handling** → **MCP protocol compliance** (MCPError, Response structs)
- **Connection encapsulation** → **Resource management** (MCPConnection struct)
- **Protocol implementation** → **Operation phase readiness** (complete handshake sequence)

### Portfolio Development Value

**Advanced technical demonstration capabilities**:

- Go CLI development proficiency with advanced patterns
- Professional software development practices
- Cross-language integration preparation (Go client → TypeScript servers)
- Industry-standard CLI conventions and user experience design
- Progressive learning approach and technical decision-making process
- Process management and system integration skills
- Advanced Go patterns: maps, constructors, method design, error handling
- Real-world architecture patterns: composition, dependency injection, state management
- Command layer architecture with consistent patterns and explicit error handling
- Configuration management with transactional updates and memory safety
- Helper function design for reusable components
- MCP protocol implementation with structured error handling
- Real MCP server integration with dev container setup

## Connection to Production MCP Client

**Direct pattern translation from workspace manager to MCP client**:

- **Workspace projects** → **MCP servers**
- **Project lifecycle** → **Server connection management**
- **Health checking** → **Server connectivity verification**
- **Process tracking** → **Connection state management**
- **Configuration management** → **Server credentials and endpoints**
- **Error categorization** → **User vs system vs network errors**
- **Command patterns** → **MCP tool execution and orchestration**
- **Configuration persistence** → **Server state management with transactional safety**
- **Helper functions** → **Reusable connection and protocol management**

**The complete Example 3 implementation serves as the foundation** for persistent MCP connections, demonstrating all patterns needed for production MCP server orchestration with proven helper functions, structured error handling, and real server integration.