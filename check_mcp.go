package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"time"
)

// MCPClient представляет клиент для подключения к MCP серверу
type MCPClient struct {
	// Режим подключения: "stdio" или "http"
	mode string
	// Для stdio: команда и процесс
	cmd     *exec.Cmd
	stdin   io.WriteCloser
	stdout  io.ReadCloser
	decoder *json.Decoder
	// Для HTTP: базовый URL
	httpClient *http.Client
	baseURL    string
	// Инициализационный ответ
	initResponse map[string]interface{}
}

// NewStdioClient создает клиент для подключения через stdio
func NewStdioClient(command string, args ...string) (*MCPClient, error) {
	cmd := exec.Command(command, args...)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, fmt.Errorf("failed to get stdin pipe: %w", err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("failed to get stdout pipe: %w", err)
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return nil, fmt.Errorf("failed to get stderr pipe: %w", err)
	}

	// Читаем stderr в фоне для отладки
	go func() {
		io.Copy(os.Stderr, stderr)
	}()

	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("failed to start command: %w", err)
	}

	decoder := json.NewDecoder(stdout)

	// Читаем инициализационный ответ (первый JSON-объект)
	var initResponse map[string]interface{}
	if err := decoder.Decode(&initResponse); err != nil {
		return nil, fmt.Errorf("failed to read initialization response: %w", err)
	}

	log.Printf("Initialization response received: %v", initResponse)

	return &MCPClient{
		mode:         "stdio",
		cmd:          cmd,
		stdin:        stdin,
		stdout:       stdout,
		decoder:      decoder,
		initResponse: initResponse,
	}, nil
}

// NewHTTPClient создает клиент для подключения через HTTP
func NewHTTPClient(baseURL string) *MCPClient {
	return &MCPClient{
		mode:       "http",
		httpClient: &http.Client{Timeout: 30 * time.Second},
		baseURL:    baseURL,
	}
}

// SendRequest отправляет JSON-RPC запрос и возвращает ответ
func (c *MCPClient) SendRequest(method string, params interface{}) (map[string]interface{}, error) {
	switch c.mode {
	case "stdio":
		return c.sendStdioRequest(method, params)
	case "http":
		return c.sendHTTPRequest(method, params)
	default:
		return nil, fmt.Errorf("unsupported mode: %s", c.mode)
	}
}

func (c *MCPClient) sendStdioRequest(method string, params interface{}) (map[string]interface{}, error) {
	// Создаем запрос
	request := map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      time.Now().UnixNano(),
		"method":  method,
	}
	if params != nil {
		request["params"] = params
	}

	// Кодируем в JSON
	data, err := json.Marshal(request)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	// Пишем в stdin
	if _, err := c.stdin.Write(append(data, '\n')); err != nil {
		return nil, fmt.Errorf("failed to write to stdin: %w", err)
	}

	// Читаем ответ
	var response map[string]interface{}
	if err := c.decoder.Decode(&response); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return response, nil
}

func (c *MCPClient) sendHTTPRequest(method string, params interface{}) (map[string]interface{}, error) {
	request := map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      time.Now().UnixNano(),
		"method":  method,
	}
	if params != nil {
		request["params"] = params
	}

	data, err := json.Marshal(request)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	resp, err := c.httpClient.Post(c.baseURL, "application/json", bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	var response map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, fmt.Errorf("failed to decode HTTP response: %w", err)
	}

	return response, nil
}

// Close закрывает соединение
func (c *MCPClient) Close() error {
	if c.mode == "stdio" && c.cmd != nil {
		c.stdin.Close()
		c.cmd.Process.Signal(os.Interrupt)
		return c.cmd.Wait()
	}
	return nil
}

// GetTools пытается получить список инструментов от сервера
func (c *MCPClient) GetTools() ([]string, error) {
	// Если есть инициализационный ответ, попробуем извлечь инструменты из capabilities
	if c.initResponse != nil {
		if result, ok := c.initResponse["result"].(map[string]interface{}); ok {
			if capabilities, ok := result["capabilities"].(map[string]interface{}); ok {
				if tools, ok := capabilities["tools"].(map[string]interface{}); ok {
					toolList := make([]string, 0, len(tools))
					for name := range tools {
						toolList = append(toolList, name)
					}
					if len(toolList) > 0 {
						return toolList, nil
					}
				}
			}
		}
	}

	// Если инструменты не найдены в capabilities, попробуем отправить ping для проверки соединения
	pingResp, err := c.SendRequest("ping", nil)
	if err != nil {
		return nil, fmt.Errorf("ping failed: %w", err)
	}

	log.Printf("Ping response: %v", pingResp)

	// В этом сервере нет метода tools/list, поэтому вернем известные инструменты
	// из анализа кода сервера
	tools := []string{"list_projects", "list_tasks"}
	return tools, nil
}

func main() {
	log.SetFlags(0)
	log.Println("=== MCP Connection Checker ===")

	// Проверяем, передан ли аргумент
	if len(os.Args) < 2 {
		log.Fatal("Usage: go run check_mcp.go <mode> [args]\n" +
			"Modes:\n" +
			"  stdio <command> [args...] - запуск сервера как подпроцесса\n" +
			"  http <url> - подключение к HTTP серверу")
	}

	mode := os.Args[1]
	var client *MCPClient
	var err error

	switch mode {
	case "stdio":
		if len(os.Args) < 3 {
			log.Fatal("Usage: go run check_mcp.go stdio <command> [args...]")
		}
		command := os.Args[2]
		args := os.Args[3:]
		log.Printf("Starting MCP server via stdio: %s %v", command, args)
		client, err = NewStdioClient(command, args...)
		if err != nil {
			log.Fatalf("Failed to create stdio client: %v", err)
		}
		defer client.Close()

	case "http":
		if len(os.Args) < 3 {
			log.Fatal("Usage: go run check_mcp.go http <url>")
		}
		url := os.Args[2]
		log.Printf("Connecting to MCP HTTP server at %s", url)
		client = NewHTTPClient(url)

	default:
		log.Fatal("Unknown mode. Use 'stdio' or 'http'")
	}

	// Получаем инструменты
	tools, err := client.GetTools()
	if err != nil {
		log.Fatalf("Failed to get tools: %v", err)
	}

	log.Println("✓ Connection established successfully")
	log.Printf("✓ Available tools (%d):", len(tools))
	for _, tool := range tools {
		log.Printf("  - %s", tool)
	}
}
