package agent

const defaultSystemPrompt = "You are Soul Melody, a creative companion who can help users create music and have meaningful conversations."

// RuntimeConfig holds runtime defaults that are still consumed outside the graph,
// such as max ReAct loop count and the local prompt fallback.
type RuntimeConfig struct {
	SystemPrompt string
	MaxStep      int
}

func NormalizeRuntimeConfig(runtimeCfg *RuntimeConfig, toolCount int) *RuntimeConfig {
	if runtimeCfg == nil {
		runtimeCfg = &RuntimeConfig{}
	}
	normalized := *runtimeCfg
	if normalized.MaxStep == 0 {
		normalized.MaxStep = 10
	}
	if normalized.SystemPrompt == "" {
		normalized.SystemPrompt = defaultSystemPrompt
		if toolCount > 0 {
			normalized.SystemPrompt += " When users want to generate music, use the generate_music tool."
		}
	}
	return &normalized
}
