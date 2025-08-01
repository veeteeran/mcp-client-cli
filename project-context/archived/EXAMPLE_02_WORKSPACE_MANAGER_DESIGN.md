# Workspace Manager Design Decisions Summary

## Project Overview

Building a Go CLI workspace manager for **Example 2** of the CLI learning progression. This tool will demonstrate:

- **Error handling sophistication**
- **Program organization patterns**
- **Configuration management**

The workspace manager will simulate multi-project coordination patterns needed for the eventual MCP client development.

**Current Status**: SaveConfig complete, main.go basic routing started, needs completion for fully functional workspace manager.

## Configuration Design Decisions ✅

### Project Information Structure

**Required fields:**

- `name` - identifier like "weather-server", "github-server"
- `path` - filesystem location (`/users/viet/mcp-server-tutorial`)
- `type` - project type ("mcp-server")

**Optional fields:**

- `command` - how to start the server ("npm start")
- `mode` - communication method ("stdio" vs "http")
- `description` - human-readable notes

**Key insight**: MCP servers use **stdio mode** (like bash communication), not HTTP servers with ports.

### Configuration File Location

**Decision**: `~/.workspace-manager/config.yaml`

- **Global config** for single source of truth
- **Simple approach** (not XDG standard) for learning project
- **Future enhancement**: Add XDG support later

### Missing Configuration Handling

**Decision**: **Hybrid approach** ✅ COMPLETE

- **Interactive mode** (terminal): Prompt user to create config
- **Non-interactive mode** (scripts): Graceful degradation with empty config
- **Dependencies needed**: `github.com/mattn/go-isatty` for terminal detection

### Configuration Priority Order

**Decision**: Standard CLI precedence (highest to lowest)

1. **Command-line flags** - explicit user intent
2. **Environment variables** - system/session configuration
3. **Config file** - persistent user preferences
4. **Built-in defaults** - sensible fallbacks

### Example Configuration Structure

```yaml
# ~/.workspace-manager/config.yaml
defaults:
  timeout: 10s
  log_level: info
  fail_fast: false # Continue on failures, show summary

projects:
  - name: weather-server
    path: /users/viet/mcp-server-tutorial
    type: mcp-server
    command: npm start
    mode: stdio
    description: "Weather MCP server with alerts and forecasts"

  - name: github-server
    path: /users/viet/github-mcp-server
    type: mcp-server
    command: npm start
    mode: stdio
    description: "GitHub MCP server with 5 tools"
```

## Program Organization Decisions ✅

### Package Structure

**Decision**: **Functional organization**

```
examples/02-cli-structure/
├── main.go                    # Entry point - coordination only (basic routing started)
├── internal/
│   ├── config/               # Configuration loading & validation ✅
│   │   ├── config.go
│   │   └── types.go
│   ├── workspace/            # Core business logic ✅
│   │   ├── manager.go        # Workspace management
│   │   ├── project.go        # Project operations
│   │   └── health.go         # Health checking logic
│   ├── commands/             # Command implementations ✅ COMPLETE
│   │   ├── status.go         # Status command ✅
│   │   ├── add.go           # Add project command ✅
│   │   ├── health.go        # Health check command ✅
│   │   ├── start.go         # Start command ✅
│   │   └── stop.go          # Stop command ✅
│   └── errors/              # Error handling (not implemented)
│       ├── types.go         # Error type definitions
│       └── handlers.go      # Error handling logic
├── go.mod                   # Module for this example
├── internal/config/         # Root-level config package ✅
│   └── saver.go            # SaveConfig implementation ✅
└── config/
    └── example-config.yaml  # Example configuration
```

**Rationale**: Clear separation of concerns, easy to find related functionality, good for learning CLI patterns.

### Configuration Passing Strategy

**Decision**: **Dependency injection**

```go
// Example pattern
func NewManager(config *config.Config, configSaver func(*config.Config) error, logger *log.Logger) *Manager
func (m *Manager) CheckHealth() error
```

**Rationale**:

- Explicit dependencies (easy to see what each component needs)
- Easiest to test (can mock any dependency)
- Compile-time safety (no runtime type assertions)
- **Future option**: Can refactor to context-based later

### main.go Responsibilities

**Decision**: **Coordination only**

```go
func main() {
    // 1. Parse command-line arguments
    // 2. Load configuration
    // 3. Set up logging
    // 4. Create business objects using NewManager()
    // 5. Execute command
    // 6. Handle results and exit
}
```

**What main.go should NOT do**: Business logic, complex error handling, YAML parsing details, command implementation.

## Error Handling Design Decisions ✅

### Error Categories

**Decision**: **Four-category system**

1. **User Errors** (user can fix)

   - Examples: Invalid commands, nonexistent project names, bad arguments
   - **Strategy**: Clear message + help + exit, don't retry

2. **System Errors** (environmental issues)

   - Examples: File permissions, network timeouts, disk full
   - **Strategy**: Technical details + suggestions + maybe retry

3. **Configuration Errors** (config file problems)

   - Examples: Invalid YAML, missing fields, duplicate names
   - **Strategy**: Point to specific location + suggest fixes

4. **Unknown Errors** (catchall)
   - Examples: Unexpected situations not fitting other categories
   - **Strategy**: Generic handling with technical details

### Error Message Verbosity

**Decision**: **Helpful level by default**

```
❌ Error: Invalid YAML syntax in ~/.workspace-manager/config.yaml
Line 5: found character '\t' that cannot start any token
```

**Not minimal**: "Invalid configuration file"
**Not verbose**: Full context with tips and suggestions

**Future enhancement**: Add `--verbose` flag for technical details.

### Partial Failure Handling

**Decision**: **Configurable behavior**

```yaml
defaults:
  fail_fast: false # Continue processing, show summary (default)
  # fail_fast: true   # Stop on first failure
```

**Example output** (fail_fast: false):

```
✅ weather-server: healthy
❌ github-server: connection timeout
✅ go-cli-client: healthy

Summary: 2/3 projects healthy (1 failed)
```

## Dependencies Required

### Go Modules

```go
// go.mod additions needed:
require (
    gopkg.in/yaml.v3 v3.0.1              // YAML parsing
    github.com/mattn/go-isatty v0.0.19    // Terminal detection
)
```

### Why These Dependencies

- **yaml.v3**: For parsing YAML configuration files
- **go-isatty**: For detecting if running in terminal vs script (hybrid missing config handling)

## Implementation Learning Objectives

### Configuration Management Patterns

- YAML loading and validation
- Priority-based configuration merging
- Hybrid interactive/non-interactive handling
- Environment variable integration

### CLI Program Organization

- Package structure and separation of concerns
- Dependency injection patterns
- Command pattern implementation
- Error handling across package boundaries

### Error Handling Sophistication

- Categorized error types
- Context-preserving error messages
- Graceful degradation strategies
- User-friendly error formatting

## Target CLI Commands

```bash
# Basic operations
./workspace-manager status                    # Show all project status ✅
./workspace-manager add --name=proj --path=/path --type=mcp-server  # ✅
./workspace-manager health --timeout=5s       # Health check all projects ✅
./workspace-manager start --name=weather-server  # ✅ Handler ready
./workspace-manager stop --name=weather-server   # ✅ Handler ready

# With configuration options
./workspace-manager status --fail-fast        # Override config setting (pending)
./workspace-manager health --verbose          # Show technical details ✅

# First-time setup
./workspace-manager status                    # Prompts to create config if missing ✅
```

## Connection to MCP Client Development

This workspace manager **directly prepares for MCP client patterns**:

- **Multi-server management** → Managing multiple MCP servers
- **Configuration complexity** → Server connection details, API keys
- **Error handling** → Network failures, server unavailability
- **Health checking** → MCP server connectivity testing
- **CLI organization** → Professional command-line tool structure

## Implementation Status Update - SAVECONFIG COMPLETE ✅

### Configuration Management ✅ COMPLETE

- ✅ **Configuration types implemented** (`internal/config/types.go`)
- ✅ **YAML loading with hybrid detection** (`internal/config/loader.go`)
- ✅ **All test scenarios verified** (existing config, missing+terminal, missing+script)
- ✅ **Round-trip functionality** (create → save → load cycle working)
- ✅ **Dependencies integrated** (yaml.v3, go-isatty working correctly)
- ✅ **Configuration persistence** - SaveConfig implementation complete
- ✅ **Copy-modify-save pattern** - AddProject implements safe config modification

### Core Functionality ✅ COMPLETE

- ✅ **Workspace Manager Core** - Complete with constructor pattern and state management
  - ✅ `internal/workspace/manager.go` - Manager with `NewManager()` constructor and dependency injection
  - ✅ `internal/workspace/health.go` - MCP protocol health checking with configurable timeouts
  - ✅ `internal/workspace/project.go` - Complete project lifecycle management
- ✅ **AddProject method** - Copy-modify-save pattern working
- ✅ **Manager-SaveConfig integration** - Error handling and state updates working

### Command Layer Implementation ✅ COMPLETE

**Implemented Commands ✅:**
- ✅ `internal/commands/health.go` - Health checking with professional CLI formatting using status symbols
- ✅ `internal/commands/add.go` - Project addition with NewFlagSet pattern and validation
- ✅ `internal/commands/status.go` - Status command handling with ProjectStatus design and structured output
- ✅ `internal/commands/start.go` - Start project command handler with explicit error handling
- ✅ `internal/commands/stop.go` - Stop project command handler with symmetric lifecycle operations

**Advanced Go Patterns from Command Work:**
- ✅ **NewFlagSet pattern**: Individual flag sets per command avoiding global conflicts
- ✅ **Error context preservation**: Storing actual errors vs string messages for debugging capability
- ✅ **Go zero values**: Automatic nil initialization for optional Error fields in structs
- ✅ **Enum-like constants**: String constants with custom types (ProjectStatusType) for type safety
- ✅ **Professional CLI formatting**: Status symbols, tab indentation, summary statistics
- ✅ **Structured data models**: ProjectStatus with distinctive terminology from health checking

**Pending Integration ❌:**
- 🔄 **Main.go integration** - Basic structure started, needs completion
- ❌ End-to-end CLI testing with real workflow

### Advanced Go Patterns Mastered ✅

**Process Management & System Integration:**
- ✅ **Process creation**: `exec.Command(parts[0], parts[1:]...)` with argument parsing
- ✅ **Working directory control**: `cmd.Dir = project.Path` for execution context
- ✅ **Process lifecycle**: `cmd.Start()` for background execution with proper cleanup
- ✅ **Process verification**: `cmd.Process.Signal(syscall.Signal(0))` for liveness checking
- ✅ **Resource management**: `defer` cleanup patterns and process termination

**Advanced Map Operations:**
- ✅ **Map initialization**: `make(map[string]*exec.Cmd)` in constructor for proper allocation
- ✅ **Existence checking**: `_, exists := map[key]` pattern for safe lookups
- ✅ **State tracking**: Store running processes by name for lifecycle coordination
- ✅ **Cleanup operations**: `delete(map, key)` after process termination

**Constructor Pattern:**
- ✅ **Comprehensive initialization**: All fields set including complex types in `NewManager()`
- ✅ **Dependency injection**: Pass required dependencies explicitly (config, logger, configSaver)
- ✅ **Proper field setup**: Initialize maps and establish clean API contracts

**Method Design Patterns:**
- ✅ **Cross-package limitations discovered**: Cannot add methods to external types like `config.Project`
- ✅ **Error-first APIs**: Return errors for uncertain states vs boolean guessing (`CheckProjectRunning`)
- ✅ **Read-only conventions**: "Check" methods don't modify state (principle of least surprise)
- ✅ **Manager coordination**: Use coordinator types vs extending data types (Go best practice)

**Memory Management & File Operations:**
- ✅ **Shallow vs deep copy**: Understanding that `configCopy := *m.config` copies struct but shares slice
- ✅ **Manual slice copying**: `make()` + `copy()` pattern for independent slices
- ✅ **Garbage collection**: Automatic cleanup of unreferenced objects when `m.config = &configCopy`
- ✅ **File I/O patterns**: `os.WriteFile()` with proper file permissions (0644)
- ✅ **YAML marshaling**: `yaml.Marshal()` for struct-to-file conversion
- ✅ **Function signatures**: Matching expected signatures between Manager and implementation

**Copy-Modify-Save Pattern:**
- ✅ **Transactional updates**: Either fully succeeds or original unchanged
- ✅ **Avoiding rollback complexity**: Work on copies, update only on success
- ✅ **Error handling**: File system errors vs marshaling errors
- ✅ **State consistency**: Manager config matches saved file state

**Error Handling Sophistication:**
- ✅ **Specific error messages**: Help users understand exactly what went wrong
- ✅ **Error propagation**: When to wrap vs return errors directly
- ✅ **Ambiguous state handling**: Return errors when uncertain vs false positives
- ✅ **Resource cleanup**: Ensure cleanup even when operations fail

### Implementation Achievements Summary

**Complete Manager Implementation with SaveConfig Integration:**
```go
// Constructor with proper initialization and configSaver integration
func NewManager(config *config.Config, configSaver func(*config.Config) error, logger *log.Logger) *Manager {
    return &Manager{
        config:          config,
        configSaver:     configSaver,
        logger:          logger,
        runningProjects: make(map[string]*exec.Cmd), // Critical map initialization
    }
}

// AddProject with copy-modify-save pattern
func (m *Manager) AddProject(name string, path string, projectType string) error {
    // Copy the original config in case save fails
    configCopy := *m.config
    configCopy.Projects = make([]config.Project, len(configCopy.Projects))
    copy(configCopy.Projects, m.config.Projects)
    
    // Modify the copy
    newProject := config.Project{Name: name, Path: path, Type: projectType}
    configCopy.Projects = append(configCopy.Projects, newProject)

    // Save the modified copy
    saveError := m.configSaver(&configCopy)
    if saveError != nil {
        return saveError
    }

    // Update manager state only after successful save
    m.config = &configCopy
    return nil
}

// SaveConfig implementation
func SaveConfig(config *Config) error {
    yamlData, marshallError := yaml.Marshal(config)
    if marshallError != nil {
        return marshallError
    }

    const filePermissions os.FileMode = 0644
    writeFileError := os.WriteFile("config.yaml", yamlData, filePermissions)
    return writeFileError
}
```

### Next Implementation Phase - Complete Main.go Integration

**Immediate Next Steps:**
- [ ] Complete main.go command routing for all commands (add, health, status, start, stop)
- [ ] Add error handling in main.go for command execution
- [ ] End-to-end testing - Verify all components work together
- [ ] Functional workspace manager ready for Example 3

### Key Learning Achievements for MCP Client Development

**Direct pattern translation from workspace manager to MCP client:**
- **Workspace projects** → **MCP servers** (same coordination patterns)
- **Project lifecycle** → **Server connection management** (same state tracking)
- **Health checking** → **Server connectivity verification** (same protocol patterns)
- **Process tracking** → **Connection state management** (same map operations)
- **Configuration management** → **Server credentials and endpoints** (same YAML patterns)
- **Error categorization** → **User vs system vs network errors** (same error-first design)
- **Configuration persistence** → **Server state management** (same copy-modify-save pattern)

**The workspace manager provides a comprehensive learning foundation** demonstrating all Go patterns needed for production MCP server orchestration, with real process management, system integration experience, configuration persistence with transactional safety, and complete command layer implementation. Main.go completion will provide the full CLI development experience needed for the MCP client.

---

_This design summary captures all decisions and achievements from the SaveConfig complete implementation for Example 2 of the Go CLI learning progression._