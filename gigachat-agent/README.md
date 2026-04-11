# Gigachat CLI Agent

A command-line utility written in Go for interacting with the Gigachat LLM API. The agent handles authentication token management, reads system prompts from files, and provides a simple interface for sending queries to the Gigachat API.

## Features

- **Authentication Management**: Automatically obtains and refreshes OAuth2 tokens
- **System Prompts**: Reads system prompts from files specified via command-line arguments
- **Flexible Input**: Accepts queries from command-line arguments or stdin
- **Multiple Output Formats**: Supports text and JSON output formats
- **Token Caching**: Caches authentication tokens to reduce API calls
- **Comprehensive Error Handling**: Detailed error messages and appropriate exit codes
- **Configurable Logging**: Configurable log levels and formats with file output
- **File Logging**: All requests, responses, and errors are logged to a file with format `<дата-время> <заголовки> <тело>`
- **Clean Console Output**: Only LLM responses are shown in console, all other output goes to log file
- **MCP Integration**: Connect to multiple Model Context Protocol (MCP) servers, automatically convert tools to Gigachat functions for native function calling

## MCP Integration

The Gigachat Agent supports connecting to multiple Model Context Protocol (MCP) servers, enabling the LLM to call external tools via function calling.

### Configuration

Create an `mcp-config.yaml` file in the project root (or specify path via `--mcp-config` flag). Example:

```yaml
mcp:
  services:
    - name: todoist
      type: http
      url: http://localhost:8080
      enabled: true
    - name: local_script
      type: stdio
      command: python
      args: ["-m", "my_mcp_server"]
      enabled: false
```

### Usage

When MCP services are configured and enabled, the agent will automatically discover available tools and convert them to Gigachat function definitions. These functions are included in the API request via the `functions` field, enabling native function calling.

Example workflow:
1. Start an MCP server (e.g., todoist-mcp-server)
2. Run the agent with `--mcp-config mcp-config.yaml`
3. The agent will convert MCP tools to functions and list them in logs
4. Ask a query that requires tool usage (e.g., "List my Todoist projects")
5. The LLM will use native function calling with `finish_reason: "function_call"`
6. The agent executes the function and includes the result in the conversation

### Supported MCP Servers

- **HTTP-based**: Any MCP server exposing HTTP JSON-RPC endpoint
- **Stdio-based**: MCP servers that communicate via standard input/output

### Example: Todoist Integration

The agent includes built‑in support for the `todoist-mcp-server`. Ensure the server is running at `http://localhost:8080` and add the configuration as shown above. The agent will then be able to list projects and tasks via the LLM.

## Installation

### Prerequisites

- Go 1.21 or higher
- Gigachat API credentials (Client ID and Client Secret)

### From Source

```bash
# Clone the repository
git clone <repository-url>
cd gigachat-agent

# Build the application
make build

# Install globally
make install
```

### Using Go Install

```bash
go install gigachat-agent/cmd/gigachat@latest
```

## Configuration

### Environment Variables

Create a `.env` file based on `.env.example`:

```bash
cp .env.example .env
```

Edit the `.env` file with your credentials:

```env
# Gigachat API Configuration
GIGACHAT_CLIENT_ID=your_client_id_here
GIGACHAT_CLIENT_SECRET=your_client_secret_here

# API Settings
GIGACHAT_API_BASE_URL=https://api.gigachat.ai

# Token Management
GIGACHAT_TOKEN_REFRESH_INTERVAL=55m
GIGACHAT_TOKEN_CACHE_PATH=~/.config/gigachat/token.json

# Request Settings
GIGACHAT_REQUEST_TIMEOUT=30s
GIGACHAT_MAX_RETRIES=3

# Logging
GIGACHAT_LOG_LEVEL=info
GIGACHAT_LOG_FORMAT=text

# Output
GIGACHAT_OUTPUT_FORMAT=text
```

### Command-Line Arguments

```bash
gigachat --help
```

```
CLI utility for interacting with Gigachat LLM

This tool allows you to send queries to the Gigachat API with a system prompt
loaded from a file. It handles authentication token management automatically.

Usage:
  gigachat [flags]

Flags:
  -c, --config string          Path to config file (optional)
  -h, --help                   help for gigachat
  -l, --log-file string        Path to log file (default: gigachat-agent.log)
  -m, --mcp-config string      Path to MCP configuration file (optional)
  -o, --output string          Output format: text or json (default "text")
  -q, --query string           User query (optional, can be read from stdin)
  -s, --system-prompt string   Path to system prompt file (required)
  -v, --verbose                Enable verbose logging
```

## Usage Examples

### Basic Usage

```bash
# Create a system prompt file
echo "You are a helpful assistant that translates English to French." > system_prompt.txt

# Send a query
gigachat --system-prompt system_prompt.txt --query "Hello, how are you?"
```

### Using stdin for Query

```bash
echo "Translate: Good morning" | gigachat --system-prompt system_prompt.txt
```

### JSON Output

```bash
gigachat --system-prompt system_prompt.txt --query "Hello" --output json
```

### Verbose Logging

```bash
gigachat --system-prompt system_prompt.txt --query "Hello" --verbose
```

### File Logging

```bash
# Log to default file (gigachat-agent.log in current directory)
gigachat --system-prompt system_prompt.txt --query "Hello" --log-file gigachat-agent.log

# Log to custom file
gigachat --system-prompt system_prompt.txt --query "Hello" --log-file /var/log/gigachat.log

# Combine with verbose logging
gigachat --system-prompt system_prompt.txt --query "Hello" --verbose --log-file debug.log
```

### With Configuration File

```bash
gigachat --system-prompt system_prompt.txt --query "Hello" --config custom-config.yaml
```

## Project Structure

```
gigachat-agent/
├── cmd/gigachat/main.go          # Entry point
├── internal/
│   ├── config/                   # Configuration management
│   ├── auth/                     # Authentication and token management
│   ├── api/                      # Gigachat API client
│   ├── cli/                      # CLI parsing
│   └── logger/                   # Logging utilities
├── pkg/utils/                    # Utility functions
├── scripts/                      # Build and test scripts
├── go.mod                        # Go module definition
├── Makefile                      # Build automation
├── .env.example                  # Example environment variables
└── README.md                     # This file
```

## Development

### Building

```bash
make build        # Build for current platform
make build-all    # Build for all platforms (Linux, Darwin, Windows)
make install      # Install to GOPATH/bin
```

### Testing

```bash
make test         # Run tests
make test-coverage # Run tests with coverage report
```

### Linting

```bash
make lint         # Run linter
```

### Dependencies

```bash
make deps         # Update dependencies
```

## Error Handling

The application uses the following exit codes:

- `0`: Success
- `1`: General error
- `2`: Configuration error
- `3`: Authentication error
- `4`: API error
- `5`: File system error

## Token Caching

Authentication tokens are cached in `~/.config/gigachat/token.json` by default. This reduces the number of authentication requests to the API. Tokens are automatically refreshed before they expire.

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests for new functionality
5. Run tests and linting
6. Submit a pull request

## License

[Specify your license here]

## Acknowledgments

- Built with Go and the excellent Go ecosystem
- Uses Resty for HTTP client functionality
- Uses Cobra for CLI parsing
- Uses Logrus for structured logging