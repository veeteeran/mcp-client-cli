# CLI Development Context

## Development Environment
- **Location**: `/users/viet/mcp-client-cli/`
- **Existing servers**: 
  - Weather: `/users/viet/mcp-server-tutorial/`
  - GitHub: `/users/viet/github-mcp-server/`

## CLI Design Philosophy
- **User experience first**: Natural command syntax
- **Multi-server coordination**: Seamless integration
- **Performance focused**: Fast startup, efficient execution

## Command Structure (Planned)
```bash
dev-assistant status          # Daily overview
dev-assistant weather         # Quick weather check  
dev-assistant commits --since=yesterday
dev-assistant research "topic"