package nodes

import "github.com/cloudwego/eino/schema"

func cloneMessages(messages []*schema.Message) []*schema.Message {
	if len(messages) == 0 {
		return nil
	}

	cloned := make([]*schema.Message, 0, len(messages))
	for _, msg := range messages {
		if msg == nil {
			continue
		}
		copied := *msg
		if len(msg.ToolCalls) > 0 {
			copied.ToolCalls = append([]schema.ToolCall(nil), msg.ToolCalls...)
		}
		cloned = append(cloned, &copied)
	}
	return cloned
}
