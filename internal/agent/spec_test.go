package agent

import "testing"

func TestToolEnabled(t *testing.T) {
	t.Run("defaults to enabled when spec is nil", func(t *testing.T) {
		var spec *Spec
		if !spec.IsToolEnabled("generate_music") {
			t.Fatal("expected tool to be enabled by default")
		}
	})

	t.Run("respects node level disable switch", func(t *testing.T) {
		spec := &Spec{
			Nodes: NodesConfig{
				ToolNode: NodeConfig{Enabled: false},
			},
			Tools: []ToolDef{{Name: "generate_music", Enabled: true}},
		}

		if spec.IsToolEnabled("generate_music") {
			t.Fatal("expected tool to be disabled when tool node is disabled")
		}
	})

	t.Run("respects explicit tool config", func(t *testing.T) {
		spec := &Spec{
			Nodes: NodesConfig{
				ToolNode: NodeConfig{Enabled: true},
			},
			Tools: []ToolDef{{Name: "generate_music", Enabled: false}},
		}

		if spec.IsToolEnabled("generate_music") {
			t.Fatal("expected tool to be disabled")
		}
	})

	t.Run("defaults undeclared tools to enabled", func(t *testing.T) {
		spec := &Spec{
			Nodes: NodesConfig{
				ToolNode: NodeConfig{Enabled: true},
			},
		}

		if !spec.IsToolEnabled("generate_music") {
			t.Fatal("expected undeclared tool to inherit default enabled behavior")
		}
	})
}

func TestRuntimeConfig(t *testing.T) {
	spec := &Spec{
		Prompt: PromptDef{
			SystemPrompt: "  custom prompt  ",
		},
	}

	runtimeCfg := spec.ToRuntimeConfig()
	if runtimeCfg.SystemPrompt != "custom prompt" {
		t.Fatalf("unexpected system prompt: %q", runtimeCfg.SystemPrompt)
	}
}

func TestResolveChatModel(t *testing.T) {
	spec := &Spec{
		Model: ModelConfig{Provider: "minimax", Model: "global-model"},
		Nodes: NodesConfig{
			ChatNode: NodeConfig{
				Model: ModelConfig{Provider: "minimax", Model: "chat-model"},
			},
		},
	}

	got := spec.ResolveChatModel()
	if got.Model != "chat-model" {
		t.Fatalf("expected chat model override, got %q", got.Model)
	}
}

func TestResolveChatPrompt(t *testing.T) {
	spec := &Spec{
		Prompt: PromptDef{
			Key:          "global-key",
			Version:      "1",
			SystemPrompt: "global prompt",
		},
		Nodes: NodesConfig{
			ChatNode: NodeConfig{
				PromptKey: "chat-key",
			},
		},
	}

	got := spec.ResolveChatPrompt()
	if got.Key != "chat-key" {
		t.Fatalf("expected chat prompt key override, got %q", got.Key)
	}
	if got.Version != "1" {
		t.Fatalf("expected global version fallback, got %q", got.Version)
	}
	if got.SystemPrompt != "global prompt" {
		t.Fatalf("expected global system prompt fallback, got %q", got.SystemPrompt)
	}
}
