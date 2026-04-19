package httpx

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// CheckResponse returns a formatted error for non-2xx responses.
func CheckResponse(resp *http.Response, apiName string) error {
	if resp.StatusCode >= http.StatusOK && resp.StatusCode < http.StatusMultipleChoices {
		return nil
	}

	message := strings.TrimSpace(ReadErrorMessage(resp.Body))
	if message == "" {
		message = resp.Status
	}

	return fmt.Errorf("%s returned %s: %s", apiName, resp.Status, message)
}

// ReadErrorMessage extracts a human-readable message from an HTTP error body.
func ReadErrorMessage(body io.Reader) string {
	payload, err := io.ReadAll(body)
	if err != nil {
		return ""
	}

	text := strings.TrimSpace(string(payload))
	if text == "" {
		return ""
	}

	var generic map[string]any
	if err := json.Unmarshal(payload, &generic); err != nil {
		return text
	}

	for _, key := range []string{"message", "error", "msg"} {
		if value, ok := generic[key].(string); ok && strings.TrimSpace(value) != "" {
			return value
		}
	}

	if errValue, ok := generic["error"].(map[string]any); ok {
		if message, ok := errValue["message"].(string); ok && strings.TrimSpace(message) != "" {
			return message
		}
	}

	return text
}
