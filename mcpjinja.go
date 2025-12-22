package mcpjinja

import (
	"context"
)

// The input to the engine.
type JinjaInput struct {
	Name    string         `json:"name"`
	Source  string         `json:"source"`
	Context map[string]any `json:"ctx"`
}

// The output from the engine.
type JinjaOutput struct {
	Result string  `json:"result"`
	Error  *string `json:"error"`
}

// The engine.
type JinjaHandler func(context.Context, JinjaInput) (JinjaOutput, error)

// The error to mcp client.
type JinjaError struct {
	Code     int    `json:"code"`
	Message  string `json:"message"`
	Category string `json:"category,omitempty"`
}

// The response to the mcp client.
type JinjaResponse struct {
	Result string     `json:"result"`
	Error  JinjaError `json:"error,omitempty"`
}
