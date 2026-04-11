package logger

import (
	"strings"
	"testing"
)

func TestMaskHeaders(t *testing.T) {
	tests := []struct {
		name             string
		headers          map[string]string
		shouldContain    []string
		shouldNotContain []string
	}{
		{
			name: "Bearer token masked",
			headers: map[string]string{
				"Authorization": "Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxMjM0NTY3ODkwIiwibmFtZSI6IkpvaG4gRG9lIiwiaWF0IjoxNTE2MjM5MDIyfQ.SflKxwRJSMeKKF2QT4fwpMeJf36POk6yJV_adQssw5c",
				"Content-Type":  "application/json",
			},
			shouldContain:    []string{"Bearer <token>", "Content-Type:application/json"},
			shouldNotContain: []string{"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9", "SflKxwRJSMeKKF2QT4fwpMeJf36POk6yJV_adQssw5c"},
		},
		{
			name: "Authorization with different case",
			headers: map[string]string{
				"authorization": "Bearer secret123",
				"Content-Type":  "application/json",
			},
			shouldContain:    []string{"Bearer <token>", "Content-Type:application/json"},
			shouldNotContain: []string{"secret123"},
		},
		{
			name: "Non-Bearer auth masked",
			headers: map[string]string{
				"Authorization": "Basic dXNlcjpwYXNz",
			},
			shouldContain:    []string{"<token>"},
			shouldNotContain: []string{"Basic dXNlcjpwYXNz"},
		},
		{
			name: "No Authorization header",
			headers: map[string]string{
				"Content-Type": "application/json",
				"User-Agent":   "Test",
			},
			shouldContain:    []string{"Content-Type:application/json", "User-Agent:Test"},
			shouldNotContain: []string{"Bearer <token>", "<token>"},
		},
		{
			name:          "Empty headers",
			headers:       map[string]string{},
			shouldContain: []string{"map[]"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := maskHeaders(tt.headers)

			// Check for expected substrings
			for _, expected := range tt.shouldContain {
				if !strings.Contains(result, expected) {
					t.Errorf("Expected masked headers to contain %q, got: %s", expected, result)
				}
			}

			// Check for absent substrings
			for _, notExpected := range tt.shouldNotContain {
				if strings.Contains(result, notExpected) {
					t.Errorf("Expected masked headers NOT to contain %q, got: %s", notExpected, result)
				}
			}

			// Log the result for inspection
			t.Logf("maskHeaders output: %s", result)
		})
	}
}

func TestLogRequestWithMaskedToken(t *testing.T) {
	// Initialize logger to avoid nil pointer
	Init("debug", "text")

	headers := map[string]string{
		"Authorization": "Bearer real-token-12345",
		"Content-Type":  "application/json",
	}

	// This test just ensures LogRequest doesn't panic
	// We can't easily capture log output without mocking
	LogRequest(headers, "test body")

	// If we reach here, the test passes
}

func TestLogResponseWithMaskedToken(t *testing.T) {
	Init("debug", "text")

	headers := map[string]string{
		"Authorization": "Bearer another-real-token",
		"Content-Type":  "application/json",
	}

	LogResponse(headers, "response body")
}
