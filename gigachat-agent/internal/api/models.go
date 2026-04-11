package api

import (
	"bytes"
	"encoding/json"
)

// ChatCompletionRequest represents a request to the chat completion API
type ChatCompletionRequest struct {
	Model       string     `json:"model"`
	Messages    []Message  `json:"messages"`
	Temperature float64    `json:"temperature,omitempty"`
	MaxTokens   int        `json:"max_tokens,omitempty"`
	Stream      bool       `json:"stream,omitempty"`
	Tools       []Tool     `json:"tools,omitempty"`
	ToolChoice  string     `json:"tool_choice,omitempty"`
	Functions   []Function `json:"functions,omitempty"`
}

// FunctionCall represents a function call in a message
type FunctionCall struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

// UnmarshalJSON implements custom JSON unmarshaling for FunctionCall
// to handle both string and object formats for the arguments field.
func (fc *FunctionCall) UnmarshalJSON(data []byte) error {
	// Define a temporary struct to capture raw arguments
	type Alias FunctionCall
	temp := struct {
		*Alias
		Arguments json.RawMessage `json:"arguments"`
	}{
		Alias: (*Alias)(fc),
	}

	if err := json.Unmarshal(data, &temp); err != nil {
		return err
	}

	// Handle arguments: if it's a string, use it directly; if it's an object, marshal it to string
	if temp.Arguments == nil {
		fc.Arguments = ""
		return nil
	}

	// Check if the raw message is JSON null
	if string(temp.Arguments) == "null" {
		fc.Arguments = ""
		return nil
	}

	// Check if the raw message is a JSON string (starts and ends with quotes)
	rawStr := string(temp.Arguments)
	if len(rawStr) >= 2 && rawStr[0] == '"' && rawStr[len(rawStr)-1] == '"' {
		// It's a JSON string, unmarshal it as a string
		var str string
		if err := json.Unmarshal(temp.Arguments, &str); err != nil {
			return err
		}
		fc.Arguments = str
	} else {
		// It's a JSON object (or array, number, etc.), marshal it back to a JSON string
		// We need to keep it as a JSON string
		b, err := json.Marshal(temp.Arguments)
		if err != nil {
			return err
		}
		// Compact the JSON
		var compactJSON bytes.Buffer
		if err := json.Compact(&compactJSON, b); err != nil {
			// If compact fails, use the original bytes
			fc.Arguments = string(b)
		} else {
			fc.Arguments = compactJSON.String()
		}
	}

	return nil
}

// MarshalJSON implements custom JSON marshaling for FunctionCall
// to ensure arguments is serialized as a JSON object (not a string).
func (fc *FunctionCall) MarshalJSON() ([]byte, error) {
	type Alias FunctionCall
	var argsRaw json.RawMessage

	if fc.Arguments == "" {
		// Empty arguments become null
		argsRaw = json.RawMessage("null")
	} else {
		// Try to parse Arguments as JSON; if it's valid JSON, use it directly
		if json.Valid([]byte(fc.Arguments)) {
			argsRaw = json.RawMessage(fc.Arguments)
		} else {
			// If not valid JSON, treat it as a plain string and wrap in quotes
			// This should not happen if Arguments is always stored as JSON string
			argsRaw = json.RawMessage(`"` + fc.Arguments + `"`)
		}
	}

	aux := struct {
		*Alias
		Arguments json.RawMessage `json:"arguments"`
	}{
		Alias:     (*Alias)(fc),
		Arguments: argsRaw,
	}
	return json.Marshal(aux)
}

// Message represents a message in the chat
type Message struct {
	Role         string        `json:"role"`
	Content      string        `json:"content"`
	FunctionCall *FunctionCall `json:"function_call,omitempty"`
	Name         string        `json:"name,omitempty"`
}

// ChatCompletionResponse represents a response from the chat completion API
type ChatCompletionResponse struct {
	ID      string   `json:"id"`
	Object  string   `json:"object"`
	Created int64    `json:"created"`
	Model   string   `json:"model"`
	Choices []Choice `json:"choices"`
	Usage   Usage    `json:"usage"`
}

// Choice represents a choice in the response
type Choice struct {
	Index        int     `json:"index"`
	Message      Message `json:"message"`
	FinishReason string  `json:"finish_reason"`
}

// Usage represents token usage information
type Usage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

// Tool represents a tool that can be used by the model
type Tool struct {
	Type     string   `json:"type"`
	Function Function `json:"function"`
}

// Function represents a function definition
type Function struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Parameters  any    `json:"parameters,omitempty"`
}

// ErrorResponse represents an error response from the API
type ErrorResponse struct {
	Error ErrorDetail `json:"error"`
}

// ErrorDetail represents an API error detail
type ErrorDetail struct {
	Message string `json:"message"`
	Type    string `json:"type"`
	Code    string `json:"code"`
}
