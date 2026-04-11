package api

import (
	"encoding/json"
	"testing"
)

func TestFunctionCall_MarshalJSON(t *testing.T) {
	tests := []struct {
		name     string
		fc       FunctionCall
		wantType string // "object" or "string"
	}{
		{
			name: "JSON object arguments",
			fc: FunctionCall{
				Name:      "todoist_list_tasks",
				Arguments: `{"filter":"today"}`,
			},
			wantType: "object",
		},
		{
			name: "empty arguments",
			fc: FunctionCall{
				Name:      "test",
				Arguments: "",
			},
			wantType: "null",
		},
		{
			name: "string arguments (not JSON)",
			fc: FunctionCall{
				Name:      "test",
				Arguments: "just a string",
			},
			wantType: "string",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, err := json.Marshal(&tt.fc)
			if err != nil {
				t.Fatalf("Marshal failed: %v", err)
			}

			var m map[string]interface{}
			if err := json.Unmarshal(data, &m); err != nil {
				t.Fatalf("Unmarshal failed: %v", err)
			}

			args, ok := m["arguments"]
			if !ok {
				t.Fatal("arguments field missing")
			}

			switch tt.wantType {
			case "object":
				if _, isMap := args.(map[string]interface{}); !isMap {
					t.Errorf("arguments is %T, expected object", args)
				}
			case "null":
				if args != nil {
					t.Errorf("arguments is %v, expected null", args)
				}
			case "string":
				if _, isString := args.(string); !isString {
					t.Errorf("arguments is %T, expected string", args)
				}
			}
		})
	}
}

func TestFunctionCall_UnmarshalJSON(t *testing.T) {
	tests := []struct {
		name string
		json string
		want FunctionCall
	}{
		{
			name: "arguments as object",
			json: `{"name":"todoist_list_tasks","arguments":{"filter":"today"}}`,
			want: FunctionCall{
				Name:      "todoist_list_tasks",
				Arguments: `{"filter":"today"}`,
			},
		},
		{
			name: "arguments as string",
			json: `{"name":"test","arguments":"just a string"}`,
			want: FunctionCall{
				Name:      "test",
				Arguments: "just a string",
			},
		},
		{
			name: "arguments null",
			json: `{"name":"test","arguments":null}`,
			want: FunctionCall{
				Name:      "test",
				Arguments: "",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var fc FunctionCall
			if err := json.Unmarshal([]byte(tt.json), &fc); err != nil {
				t.Fatalf("Unmarshal failed: %v", err)
			}

			if fc.Name != tt.want.Name {
				t.Errorf("Name = %q, want %q", fc.Name, tt.want.Name)
			}
			if fc.Arguments != tt.want.Arguments {
				t.Errorf("Arguments = %q, want %q", fc.Arguments, tt.want.Arguments)
			}
		})
	}
}

func TestFunctionCall_RoundTrip(t *testing.T) {
	original := FunctionCall{
		Name:      "todoist_list_tasks",
		Arguments: `{"filter":"today"}`,
	}

	data, err := json.Marshal(&original)
	if err != nil {
		t.Fatalf("Marshal failed: %v", err)
	}

	var unmarshaled FunctionCall
	if err := json.Unmarshal(data, &unmarshaled); err != nil {
		t.Fatalf("Unmarshal failed: %v", err)
	}

	if unmarshaled.Name != original.Name {
		t.Errorf("Name mismatch: got %q, want %q", unmarshaled.Name, original.Name)
	}
	if unmarshaled.Arguments != original.Arguments {
		t.Errorf("Arguments mismatch: got %q, want %q", unmarshaled.Arguments, original.Arguments)
	}

	// Ensure arguments is serialized as object
	var m map[string]interface{}
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatalf("Unmarshal to map failed: %v", err)
	}
	args := m["arguments"]
	if _, isObject := args.(map[string]interface{}); !isObject {
		t.Errorf("arguments is %T after round-trip, expected object", args)
	}
}
