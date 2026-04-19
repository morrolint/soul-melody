package graph

import (
	"errors"
	"io"

	"github.com/cloudwego/eino/schema"
)

type reactState struct {
	History   []*schema.Message
	Steps     int
	Assistant *schema.Message
}

type toolOutcome struct {
	History      []*schema.Message
	Steps        int
	Assistant    *schema.Message
	ToolMessages []*schema.Message
}

func newReactState(messages []*schema.Message) *reactState {
	return &reactState{History: cloneMessages(messages)}
}

func cloneMessage(msg *schema.Message) *schema.Message {
	if msg == nil {
		return nil
	}
	copied := *msg
	if len(msg.ToolCalls) > 0 {
		copied.ToolCalls = append([]schema.ToolCall(nil), msg.ToolCalls...)
	}
	return &copied
}

func applyIncomingState(state *reactState, incoming *reactState) error {
	if state == nil {
		return errors.New("react graph runner: missing local state")
	}
	if incoming == nil {
		return errors.New("react graph runner: missing input state")
	}

	state.History = cloneMessages(incoming.History)
	state.Steps = incoming.Steps
	state.Assistant = cloneMessage(incoming.Assistant)
	return nil
}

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

func streamHasToolCalls(stream *schema.StreamReader[*schema.Message]) (bool, error) {
	defer stream.Close()

	for {
		msg, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			return false, nil
		}
		if err != nil {
			return false, err
		}
		if msg == nil {
			continue
		}
		if len(msg.ToolCalls) > 0 {
			return true, nil
		}
		if msg.Content == "" {
			continue
		}
		return false, nil
	}
}

func collectAssistantMessage(stream *schema.StreamReader[*schema.Message]) (*schema.Message, error) {
	defer stream.Close()

	chunks := make([]*schema.Message, 0, 8)
	for {
		msg, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			if len(chunks) == 0 {
				return schema.AssistantMessage("", nil), nil
			}
			message, concatErr := schema.ConcatMessages(chunks)
			if concatErr != nil {
				return nil, concatErr
			}
			return message, nil
		}
		if err != nil {
			return nil, err
		}
		if msg == nil {
			continue
		}
		chunks = append(chunks, msg)
	}
}
