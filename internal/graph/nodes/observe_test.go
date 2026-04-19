package nodes

import (
	"testing"

	"github.com/cloudwego/eino/schema"
)

func TestObserveRun(t *testing.T) {
	node := NewObserve()
	history, steps, err := node.Run(
		[]*schema.Message{schema.UserMessage("hi")},
		schema.AssistantMessage("", []schema.ToolCall{{ID: "call-1"}}),
		[]*schema.Message{schema.ToolMessage("done", "call-1")},
		1,
	)
	if err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
	if len(history) != 3 {
		t.Fatalf("expected 3 messages, got %d", len(history))
	}
	if steps != 2 {
		t.Fatalf("expected steps to increment, got %d", steps)
	}
}
