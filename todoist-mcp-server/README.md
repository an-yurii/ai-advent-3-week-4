# Todoist MCP Server

A Model Context Protocol (MCP) server for Todoist API access written in Go.

## Features

- **List Projects**: Retrieve all projects from your Todoist account
- **List Tasks**: Retrieve tasks with optional filtering by project, label, or filter string
- **Secure Authentication**: Uses Todoist personal access tokens
- **Containerized Deployment**: Docker and Docker Compose support
- **Production Ready**: Error handling, structured logging, health checks

## Quick Start

### Prerequisites
- Go 1.21 or later (for development)
- Docker and Docker Compose (for deployment)
- Todoist account with personal access token

### 1. Get Todoist API Token
1. Log in to [Todoist](https://todoist.com)
2. Go to **Settings** → **Integrations** → **Developer**
3. Generate a personal access token
4. Copy the token

### 2. Local Development
```bash
# Clone and setup
git clone <repository-url>
cd todoist-mcp-server

# Set up environment
cp .env.example .env
# Edit .env and add your Todoist token

# Install dependencies
go mod download

# Build and run
go build -o todoist-mcp-server ./cmd/server
TODOIST_API_TOKEN=your_token_here ./todoist-mcp-server
```

### 3. Docker Deployment
```bash
# Build and run with Docker Compose
docker-compose up --build

# Or build and run directly
docker build -t todoist-mcp-server .
docker run --rm -e TODOIST_API_TOKEN=your_token todoist-mcp-server
```

## Configuration

### Environment Variables
| Variable | Description | Default | Required |
|----------|-------------|---------|----------|
| `TODOIST_API_TOKEN` | Todoist personal access token | - | Yes |
| `LOG_LEVEL` | Logging level (debug, info, warn, error) | `info` | No |
| `LOG_FORMAT` | Log format (json, text) | `json` | No |
| `MAX_RETRIES` | Maximum retry attempts for API calls | `3` | No |
| `REQUEST_TIMEOUT` | Timeout for API requests | `30s` | No |
| `SERVER_MODE` | Server mode: `stdio` (stdin/stdout) or `http` (HTTP server) | `stdio` | No |
| `HTTP_PORT` | Port for HTTP server (if SERVER_MODE=http) | `8080` | No |
| `HTTP_HOST` | Host for HTTP server (if SERVER_MODE=http) | `0.0.0.0` | No |

## HTTP Server Mode

The MCP server can run in HTTP mode, allowing remote connections via JSON-RPC over HTTP. This is useful for integrating with clients that support HTTP-based MCP servers.

### Starting HTTP Server

Set the `SERVER_MODE` environment variable to `http` and specify the port and host:

```bash
export SERVER_MODE=http
export HTTP_PORT=8080
export HTTP_HOST=0.0.0.0
export TODOIST_API_TOKEN=your_token_here

# Run the server
go run ./cmd/server
```

Or using Docker:

```bash
docker run --rm -p 8080:8080 \
  -e SERVER_MODE=http \
  -e HTTP_PORT=8080 \
  -e HTTP_HOST=0.0.0.0 \
  -e TODOIST_API_TOKEN=your_token_here \
  todoist-mcp-server
```

### Endpoints

- `POST /` - JSON-RPC endpoint for MCP protocol
- `GET /health` - Health check endpoint returns `{"status":"ok"}`
- `GET /tools/list` - Returns list of available MCP tools with descriptions in provider format

### Example JSON-RPC Request

```bash
curl -X POST http://localhost:8080/ \
  -H "Content-Type: application/json" \
  -d '{
    "jsonrpc": "2.0",
    "id": 1,
    "method": "tools/call",
    "params": {
      "name": "list_projects",
      "arguments": {}
    }
  }'
```

### Example Tools List Request

You can get the list of available tools via HTTP GET:

```bash
curl http://localhost:8080/tools/list
```

Or via JSON-RPC:

```bash
curl -X POST http://localhost:8080/ \
  -H "Content-Type: application/json" \
  -d '{
    "jsonrpc": "2.0",
    "id": 1,
    "method": "tools/list"
  }'
```

### MCP Client Configuration for HTTP

For clients that support HTTP MCP servers (like custom integrations), you can configure them to connect to `http://localhost:8080`.

## Available Tools

### `tools/list`
Returns metadata about all available tools in the server following the MCP provider format.

**Parameters**: None

**Example Response**:
```json
{
  "name": "todoist-mcp-server",
  "version": "0.1.0",
  "description": "MCP server for Todoist API access. Provides tools to list projects and tasks from your Todoist account.",
  "functions": [
    {
      "name": "list_projects",
      "description": "Retrieves all projects from your Todoist account.",
      "parameters": {
        "type": "object",
        "properties": {}
      },
      "returns": {
        "type": "object",
        "properties": {
          "projects": {
            "type": "array",
            "items": {
              "type": "object",
              "properties": {
                "id": {"type": "string"},
                "name": {"type": "string"},
                "color": {"type": "string"},
                "parent_id": {"type": "string"},
                "order": {"type": "integer"},
                "comment_count": {"type": "integer"},
                "is_shared": {"type": "boolean"},
                "is_favorite": {"type": "boolean"},
                "inbox_project": {"type": "boolean"},
                "is_team_inbox": {"type": "boolean"},
                "view_style": {"type": "string"},
                "url": {"type": "string"},
                "created_at": {"type": "string", "format": "date-time"}
              }
            }
          },
          "metadata": {
            "type": "object",
            "properties": {
              "count": {"type": "integer"},
              "timestamp": {"type": "string", "format": "date-time"}
            }
          }
        }
      }
    },
    {
      "name": "list_tasks",
      "description": "Retrieves tasks from Todoist with optional filtering by project, label, or filter string.",
      "parameters": {
        "type": "object",
        "properties": {
          "project_id": {
            "type": "string",
            "description": "Filter tasks by project ID"
          },
          "filter": {
            "type": "string",
            "description": "Todoist filter string (e.g., 'today', 'overdue')"
          },
          "label": {
            "type": "string",
            "description": "Filter by label name"
          },
          "limit": {
            "type": "integer",
            "description": "Maximum number of tasks to return (1-100)",
            "default": 0,
            "minimum": 0,
            "maximum": 100
          }
        }
      },
      "returns": {
        "type": "object",
        "properties": {
          "tasks": {
            "type": "array",
            "items": {
              "type": "object",
              "properties": {
                "id": {"type": "string"},
                "project_id": {"type": "string"},
                "content": {"type": "string"},
                "description": {"type": "string"},
                "checked": {"type": "boolean"},
                "labels": {"type": "array", "items": {"type": "string"}},
                "priority": {"type": "integer"},
                "due": {
                  "type": "object",
                  "properties": {
                    "date": {"type": "string"},
                    "timezone": {"type": "string"},
                    "string": {"type": "string"},
                    "lang": {"type": "string"},
                    "is_recurring": {"type": "boolean"}
                  }
                },
                "url": {"type": "string"},
                "comment_count": {"type": "integer"},
                "created_at": {"type": "string", "format": "date-time"},
                "creator_id": {"type": "string"},
                "assignee_id": {"type": "string"},
                "assigner_id": {"type": "string"},
                "parent_id": {"type": "string"},
                "order": {"type": "integer"},
                "section_id": {"type": "string"}
              }
            }
          },
          "metadata": {
            "type": "object",
            "properties": {
              "count": {"type": "integer"},
              "has_more": {"type": "boolean"},
              "project_id": {"type": "string"},
              "filter_applied": {"type": "string"},
              "label_applied": {"type": "string"},
              "limit_applied": {"type": "integer"},
              "timestamp": {"type": "string", "format": "date-time"}
            }
          }
        }
      }
    }
  ]
}
```

### `list_projects`
Retrieves all projects from your Todoist account.

**Parameters**: None

**Example Response**:
```json
{
  "projects": [
    {
      "id": "1234567890",
      "name": "Personal",
      "color": "blue",
      "order": 1,
      "is_favorite": true
    }
  ],
  "metadata": {
    "count": 1,
    "timestamp": "2024-01-01T12:00:00Z"
  }
}
```

### `list_tasks`
Retrieves tasks from Todoist with optional filtering.

**Parameters**:
- `project_id` (optional): Filter tasks by project ID
- `filter` (optional): Todoist filter string (e.g., "today", "overdue")
- `label` (optional): Filter by label name
- `limit` (optional): Maximum number of tasks to return (1-100)

**Example Usage**:
```
list_tasks project_id="1234567890" filter="today" limit=10
```

## MCP Client Configuration

### Claude Desktop
Edit `~/Library/Application Support/Claude/claude_desktop_config.json` (macOS):

```json
{
  "mcpServers": {
    "todoist": {
      "command": "docker",
      "args": [
        "run",
        "--rm",
        "-i",
        "--env-file",
        "/path/to/.env",
        "todoist-mcp-server:latest"
      ]
    }
  }
}
```

### Roo Code
Edit `~/.roo-code/settings/mcp_settings.json`:

```json
{
  "mcpServers": {
    "todoist": {
      "command": "node",
      "args": ["/path/to/todoist-mcp-server/build/index.js"],
      "env": {
        "TODOIST_API_TOKEN": "your_token_here"
      }
    }
  }
}
```

## Project Structure

```
todoist-mcp-server/
├── cmd/server/main.go          # Entry point
├── internal/
│   ├── mcp/                   # MCP server implementation
│   ├── todoist/               # Todoist API client
│   └── config/                # Configuration management
├── Dockerfile                 # Production Dockerfile
├── docker-compose.yml         # Docker Compose configuration
├── .env.example               # Environment template
└── README.md                  # This documentation
```

## Development

### Building
```bash
go build -o todoist-mcp-server ./cmd/server
```

### Testing
```bash
# Run tests
go test ./...

# Build Docker image
docker build -t todoist-mcp-server .
```

### Dependencies
- `github.com/go-resty/resty/v2` - HTTP client
- `github.com/sirupsen/logrus` - Structured logging

## License

[Your License Here]

## Acknowledgments

- [Todoist](https://todoist.com) for their excellent API
- [Model Context Protocol](https://modelcontextprotocol.io) team