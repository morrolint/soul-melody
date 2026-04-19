package runtime

import (
	"context"
	"strings"
	"testing"

	"github.com/Lint/soul-melody/internal/agent"
)

func TestBuilderRejectsNilSessionStore(t *testing.T) {
	builder := NewBuilder()
	_, err := builder.Build(context.Background(), &agent.Spec{}, "token", nil)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestBuilderRejectsUnsupportedProvider(t *testing.T) {
	builder := NewBuilder()
	spec := &agent.Spec{
		Model: agent.ModelConfig{
			Provider: "openai",
			Model:    "gpt-test",
		},
	}

	_, err := builder.Build(context.Background(), spec, "token", newStubSessionStore())
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "unsupported model provider") {
		t.Fatalf("unexpected error: %v", err)
	}
}
