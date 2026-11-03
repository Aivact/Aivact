package mcpserver

import (
	"context"
	"errors"

	"github.com/Aivact/Aivact/pkg/aivact"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type Input struct {
	TaskID string `json:"task_id" jsonschema:"Prepared task identifier (32 lowercase hexadecimal characters)"`
}

func New(v *aivact.Verifier) *mcp.Server {
	return newServer(v, nil)
}

// NewAuthorized forces summary-only output and checks every tool call.
func NewAuthorized(v *aivact.Verifier, allowed func(context.Context, string) bool) *mcp.Server {
	return newServer(v, allowed)
}
func newServer(v *aivact.Verifier, allowed func(context.Context, string) bool) *mcp.Server {
	s := mcp.NewServer(&mcp.Implementation{Name: "Aivact", Version: aivact.Version}, nil)
	no, yes := false, true
	mcp.AddTool(s, &mcp.Tool{Name: "verify_task", Description: "Independently verify an operator-prepared task. Returns passed, failed or unknown with bounded evidence.", Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, DestructiveHint: &no, OpenWorldHint: &yes}}, func(ctx context.Context, _ *mcp.CallToolRequest, in Input) (*mcp.CallToolResult, map[string]any, error) {
		var values *bool
		if allowed != nil {
			if !allowed(ctx, in.TaskID) {
				return nil, nil, errors.New("Task access denied")
			}
			values = &no
		}
		report, e := v.Verify(ctx, in.TaskID, values)
		return nil, report, e
	})
	return s
}
