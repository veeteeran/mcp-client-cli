# MCP Client CLI

A Go-based CLI tool for coordinating multiple Model Context Protocol (MCP) servers. This tool provides multi-server coordination, real-time health monitoring, and workflow automation.

## Architecture

```
CLI Commands ──HTTP──► Daemon (Port 8080) ──MCP──► Weather Server (TypeScript)
                         │                    └──► GitHub Server (TypeScript)
                         │
                    Manager ◄── Persistent Connections + Tool Cache
```

**Core Components:**

- **8 Internal Packages**: cli, commands, config, daemon, manager, request, response, tools
- **HTTP Daemon**: Persistent MCP connections with graceful shutdown
- **Multi-Server Coordination**: Execute weather and GitHub tools simultaneously
- **Schema-Driven Validation**: Dynamic parameter validation using real MCP server tool schemas

## Features

### Multi-Tool Execution

Execute multiple MCP tools with parameter validation and error handling:

```bash
# Execute weather and GitHub tools simultaneously
./mcp-client tool weather get-forecast --latitude=31.7619 --longitude=-106.485
./mcp-client tool github list-issues --repo=facebook/react --state=open --limit=5
```

### Individual Tool Execution

Execute tools from connected MCP servers:

```bash
# Weather tools - Real El Paso data
./mcp-client tool weather get-forecast --latitude=31.7619 --longitude=-106.485
./mcp-client tool weather get-alerts --state="TX"

# GitHub tools - All 5 tools working with real API data
./mcp-client tool github get-repo-info --repo=microsoft/vscode
./mcp-client tool github list-issues --repo=facebook/react --state=open --limit=10
./mcp-client tool github get-pull-requests --repo=facebook/react --state=open
./mcp-client tool github get-recent-commits --repo=facebook/react --limit=10
./mcp-client tool github search-code --query="React hooks" --repo=facebook/react
```

### System Management

Monitor and manage MCP server connections:

```bash
# Health monitoring with MCP handshake verification
./mcp-client health --timeout=10s

# Real-time status tracking
./mcp-client status

# HTTP daemon management
./mcp-client daemon start  # Persistent connections
./mcp-client daemon stop   # Clean shutdown
```

## Installation

### Prerequisites

- Go 1.23.1 or later
- MCP-compliant servers (must implement Model Context Protocol specification)

### Building from Source

1. Clone the repository
2. Build the binary:
   ```bash
   go build -o mcp-client main.go
   ```
3. Run the binary:
   ```bash
   ./mcp-client daemon start
   ```

### Running with Go

```bash
go run main.go daemon start
```

## Configuration

The `config.yaml` file defines MCP server connections. Servers must implement the Model Context Protocol specification with stdin/stdout JSON-RPC communication:

```yaml
defaults:
  timeout: "10s"
  log_level: "info"

projects:
  - name: "weather"
    path: "/path/to/weather-server"
    type: "mcp-server"
    command: "node build/index.js" # MCP-compliant TypeScript/JavaScript server
    mode: "stdio"
    description: "Weather MCP server"

  - name: "github"
    path: "/path/to/github-server"
    type: "mcp-server"
    command: "node dist/index.js" # MCP-compliant TypeScript/JavaScript server
    mode: "stdio"
    description: "GitHub MCP server"

  - name: "python-tools"
    path: "/path/to/python-server"
    type: "mcp-server"
    command: "python server.py" # MCP-compliant Python server
    mode: "stdio"
    description: "Python MCP server"
```

**Requirements for MCP servers:**

- Must implement MCP protocol version "2025-06-18"
- Must support stdin/stdout JSON-RPC communication
- Must respond to MCP handshake sequence (initialize → initialized)
- Must implement standard MCP methods: `tools/list`, `tools/call`

## Usage Examples

### Basic Weather Query

```bash
./mcp-client tool weather get-forecast --latitude=31.7619 --longitude=-106.485
# or with go run
go run main.go tool weather get-forecast --latitude=31.7619 --longitude=-106.485
```

**Output**: Current El Paso weather with temperature, conditions, and wind data

### GitHub Repository Analysis

```bash
./mcp-client tool github get-repo-info --repo=microsoft/vscode
# or with go run
go run main.go tool github get-repo-info --repo=microsoft/vscode
```

**Output**: Repository statistics, recent activity, and key metrics

### Multi-Tool Coordination

```bash
./mcp-client tool weather get-forecast --latitude=31.7619 --longitude=-106.485
./mcp-client tool github list-issues --repo=facebook/react --state=open --limit=5
```

**Output**: Combined weather conditions and React project issues for informed work planning

### System Health Check

```bash
./mcp-client health --timeout=10s
# or with go run
go run main.go health --timeout=10s
```

**Output**: MCP server connection status and response times

## Current Capabilities

**Technical Features:**

- HTTP daemon with persistent MCP connections
- Schema-driven parameter validation using real tool definitions
- Multi-tool coordination with comprehensive error handling
- Real-time health monitoring and connection management
- Graceful shutdown with signal handling

**Current Output Examples:**

```
✅ Weather: 96°F, sunny, light winds
✅ GitHub: Issue #33792: Fix TypeScript error
✅ GitHub: Issue #33787: Memory leak in development mode
```

## Architecture Details

### Package Structure

- `internal/cli/`: Command-line interface handling
- `internal/commands/`: Command implementations and routing
- `internal/config/`: Configuration management and YAML parsing
- `internal/daemon/`: HTTP daemon with persistent MCP connections
- `internal/manager/`: MCP server lifecycle and connection management
- `internal/request/`: Request types and validation
- `internal/response/`: Response formatting and type safety
- `internal/tools/`: Tool execution and parameter handling

### Technical Implementation

- **HTTP Communication**: Request/response patterns with structured JSON
- **Process Management**: Daemon lifecycle with graceful shutdown
- **MCP Protocol**: Complete handshake and tool execution implementation
- **Error Handling**: Go error patterns with structured HTTP responses
- **Type Safety**: Generics and union constraints for response handling
