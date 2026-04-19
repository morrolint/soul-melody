package nodes

import (
	"testing"

	"github.com/cloudwego/eino/schema"
)

func TestRespondFinalMessage(t *testing.T) {
	node := NewRespond()
	msg, err := node.FinalMessage(schema.AssistantMessage("final", nil))
	if err != nil {
		t.Fatalf("FinalMessage returned error: %v", err)
	}
	if msg.Content != "final" {
		t.Fatalf("unexpected content: %q", msg.Content)
	}
}
