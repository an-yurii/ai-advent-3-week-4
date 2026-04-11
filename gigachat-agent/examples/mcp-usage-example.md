# MCP Integration Usage Example

This example demonstrates how to use the MCP (Model Context Protocol) integration with the gigachat-agent.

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

Create a system prompt file that instructs the LLM to use tools:

```bash
cat > system_prompt.txt << 'EOF'
You are a helpful assistant with access to Todoist tools.

You can help users manage their tasks and projects in Todoist.

Available tools:
1. todoist_list_projects - Lists all Todoist projects
2. todoist_list_tasks - Lists tasks with optional filters

When you need to use a tool, respond with:
<tool_call>
<tool_name>tool_name_here</tool_name>
<parameters>
{"param1": "value1", "param2": "value2"}
</parameters>
</tool_call>

After calling a tool, you will receive the result and can continue helping the user.
EOF
```

## Step 3: Run the Agent with MCP Configuration

Run the gigachat-agent with the MCP configuration:

```bash
./gigachat --system-prompt system_prompt.txt --mcp-config mcp-config.yaml --query "List my Todoist projects"
```

## Step 4: Expected Behavior

1. The agent will initialize the MCP manager and connect to the todoist-mcp-server
2. The system prompt will be enhanced with tool descriptions
3. The LLM will receive the query and may decide to call a tool
4. If the LLM responds with a tool call, the agent will execute it
5. The tool result will be included in the response

## Example Tool Call

When the LLM decides to call a tool, it might respond with:

```
<tool_call>
<tool_name>todoist_list_projects</tool_name>
<parameters>
{}
</parameters>
</tool_call>
```

The agent will:
1. Parse this tool call
2. Execute `todoist_list_projects` via the MCP manager
3. Receive the list of projects from Todoist
4. Format the result for the user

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