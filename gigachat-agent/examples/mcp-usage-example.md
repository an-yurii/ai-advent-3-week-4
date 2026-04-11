# MCP Integration with Function Calling

This example demonstrates how to use the MCP (Model Context Protocol) integration with the gigachat-agent using standard function calling.

## Prerequisites

1. Ensure `todoist-mcp-server` is running on `http://localhost:8080`
2. Create a system prompt file
3. Create an MCP configuration file

## Step 1: Create MCP Configuration

Create or use the existing `mcp-config.yaml` file in the project root:

```yaml
mcp:
  services:
    - name: todoist
      type: http
      url: http://localhost:8080
      enabled: true
```

## Step 2: Create a System Prompt

Create a simple system prompt file. Note: Tool descriptions are no longer needed in the system prompt as they are passed separately via the API:

```bash
cat > system_prompt.txt << 'EOF'
You are a helpful assistant with access to Todoist tools.

You can help users manage their tasks and projects in Todoist.

Use the available functions when appropriate to help the user.
EOF
```

## Step 3: Run the Agent with MCP Configuration

Run the gigachat-agent with the MCP configuration:

```bash
./gigachat --system-prompt system_prompt.txt --mcp-config mcp-config.yaml --query "List my Todoist projects"
```

## Step 4: Expected Behavior

1. The agent will initialize the MCP manager and connect to the todoist-mcp-server
2. The agent will convert MCP tools to Gigachat functions
3. Functions will be included in the API request via the `functions` field
4. The LLM will receive the query and may decide to call a function
5. If the LLM responds with `finish_reason: "function_call"`, the agent will execute it
6. The function result will be included in the response

## How Function Calling Works

The agent uses Gigachat's native function calling API:

1. **Function Discovery**: MCP tools are automatically converted to Gigachat function definitions
2. **API Request**: Functions are included in the `functions` field of the chat completion request
3. **LLM Response**: The LLM responds with `finish_reason: "function_call"` and a `function_call` object in the message
4. **Tool Execution**: The agent executes the corresponding MCP tool
5. **Result Handling**: The tool result is added to the conversation as a `function` role message

## Example API Request

When MCP tools are available, the agent sends requests like:

```json
{
  "model": "GigaChat",
  "messages": [
    {"role": "system", "content": "You are a helpful assistant..."},
    {"role": "user", "content": "List my Todoist projects"}
  ],
  "functions": [
    {
      "name": "todoist_list_projects",
      "description": "Lists all Todoist projects",
      "parameters": {
        "type": "object",
        "properties": {},
        "required": []
      }
    }
  ]
}
```

## Example LLM Response

The LLM might respond with:

```json
{
  "choices": [
    {
      "message": {
        "role": "assistant",
        "content": "",
        "function_call": {
          "name": "todoist_list_projects",
          "arguments": "{}"
        }
      },
      "finish_reason": "function_call"
    }
  ]
}
```

## Benefits of Function Calling

1. **Standardized**: Uses Gigachat's native function calling API
2. **Efficient**: Tool descriptions are not included in the system prompt, saving tokens
3. **Reliable**: No custom XML parsing required
4. **Better Integration**: Proper support for function results with `role: "function"`

## Troubleshooting

If tools are not being discovered:

1. Verify the todoist-mcp-server is running: `curl http://localhost:8080/health`
2. Check the MCP configuration file path
3. Look at the agent logs for MCP initialization messages
4. Test the MCP server directly: `curl -X POST http://localhost:8080 -H "Content-Type: application/json" -d '{"jsonrpc":"2.0","method":"tools/list","id":1}'`

## Advanced Usage

You can configure multiple MCP services in the configuration file:

```yaml
mcp:
  services:
    - name: todoist
      type: http
      url: http://localhost:8080
      enabled: true
    - name: weather
      type: http
      url: http://localhost:8081
      enabled: true
    - name: local_script
      type: stdio
      command: python
      args: ["-m", "my_mcp_server"]
      enabled: false
```

Each service will have its tools discovered and made available to the LLM.