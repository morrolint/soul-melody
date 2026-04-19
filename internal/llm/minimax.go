package llm

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/Lint/soul-melody/internal/httpx"
	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
)

// HTTPChatModel is a generic HTTP-based chat model.
type HTTPChatModel struct {
	Endpoint   string
	AuthHeader func(apiKey string) string
	Model      string
	APIKey     string
	tools      []*schema.ToolInfo
	client     *http.Client
}

// NewHTTPChatModel creates a generic HTTP chat model.
func NewHTTPChatModel(endpoint, authHeader string, model, apiKey string) *HTTPChatModel {
	return &HTTPChatModel{
		Endpoint:   endpoint,
		AuthHeader: func(_ string) string { return authHeader },
		Model:      model,
		APIKey:     apiKey,
		client:     &http.Client{},
	}
}

// WithTools implements model.ToolCallingChatModel.
func (m *HTTPChatModel) WithTools(tools []*schema.ToolInfo) (model.ToolCallingChatModel, error) {
	m.tools = tools
	return m, nil
}

type chatRequest struct {
	Model    string                   `json:"model"`
	Messages []map[string]interface{} `json:"messages"`
	Tools    []map[string]interface{} `json:"tools,omitempty"`
	Stream   bool                     `json:"stream,omitempty"`
}

type chatResponse struct {
	ID      string `json:"id"`
	Choices []struct {
		Message struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	Usage struct {
		InputTokens  int `json:"input_tokens"`
		OutputTokens int `json:"output_tokens"`
	} `json:"usage"`
}

type streamChatResponse struct {
	ID      string `json:"id"`
	Choices []struct {
		Delta struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		} `json:"delta"`
	} `json:"choices"`
}

func (m *HTTPChatModel) buildBody(msgs []*schema.Message, stream bool) (*chatRequest, error) {
	chatMsgs := make([]map[string]interface{}, len(msgs))
	for i, msg := range msgs {
		chatMsgs[i] = map[string]interface{}{
			"role":    string(msg.Role),
			"content": msg.Content,
		}
	}

	reqBody := &chatRequest{
		Model:    m.Model,
		Messages: chatMsgs,
		Stream:   stream,
	}

	if len(m.tools) > 0 {
		tools := make([]map[string]interface{}, len(m.tools))
		for i, t := range m.tools {
			tools[i] = map[string]interface{}{
				"type": "function",
				"function": map[string]interface{}{
					"name":        t.Name,
					"description": t.Desc,
					"parameters":  t.ParamsOneOf,
				},
			}
		}
		reqBody.Tools = tools
	}

	return reqBody, nil
}

func (m *HTTPChatModel) doRequest(ctx context.Context, reqBody *chatRequest) (*http.Response, error) {
	reqBytes, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, m.Endpoint, bytes.NewReader(reqBytes))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", m.AuthHeader(m.APIKey))
	req.Header.Set("Content-Type", "application/json")

	return m.client.Do(req)
}

func (m *HTTPChatModel) Generate(ctx context.Context, input []*schema.Message, opts ...model.Option) (*schema.Message, error) {
	reqBody, err := m.buildBody(input, false)
	if err != nil {
		return nil, err
	}

	resp, err := m.doRequest(ctx, reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to call API: %w", err)
	}
	defer resp.Body.Close()

	if err := httpx.CheckResponse(resp, "chat API"); err != nil {
		return nil, err
	}

	var chatResp chatResponse
	if err := json.NewDecoder(resp.Body).Decode(&chatResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	if len(chatResp.Choices) == 0 {
		return nil, fmt.Errorf("no choices in response")
	}

	return &schema.Message{
		Role:    schema.RoleType(chatResp.Choices[0].Message.Role),
		Content: chatResp.Choices[0].Message.Content,
	}, nil
}

func (m *HTTPChatModel) Stream(ctx context.Context, input []*schema.Message, opts ...model.Option) (*schema.StreamReader[*schema.Message], error) {
	reqBody, err := m.buildBody(input, true)
	if err != nil {
		return nil, err
	}

	resp, err := m.doRequest(ctx, reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to call API: %w", err)
	}

	if err := httpx.CheckResponse(resp, "chat API"); err != nil {
		resp.Body.Close()
		return nil, err
	}

	sr, sw := schema.Pipe[*schema.Message](0)

	go func() {
		defer sw.Close()
		defer resp.Body.Close()

		reader := bufio.NewReader(resp.Body)
		for {
			line, err := reader.ReadString('\n')
			if err != nil {
				if err == io.EOF {
					break
				}
				sw.Send(nil, err)
				return
			}

			line = strings.TrimSpace(line)
			if line == "" || !strings.HasPrefix(line, "data: ") {
				continue
			}

			data := strings.TrimPrefix(line, "data: ")
			if data == "[DONE]" {
				break
			}

			var event streamChatResponse
			if err := json.Unmarshal([]byte(data), &event); err != nil {
				sw.Send(nil, err)
				return
			}

			if len(event.Choices) > 0 && event.Choices[0].Delta.Content != "" {
				msg := &schema.Message{
					Role:    schema.Assistant,
					Content: event.Choices[0].Delta.Content,
				}
				sw.Send(msg, nil)
			}
		}
	}()

	return sr, nil
}

// NewMiniMaxChatModel creates a MiniMax ChatModel.
func NewMiniMaxChatModel(apiKey string) model.ToolCallingChatModel {
	return NewMiniMaxChatModelWithModel(apiKey, "MiniMax-M2.1")
}

// NewMiniMaxChatModelWithModel creates a MiniMax ChatModel with a specific model name.
func NewMiniMaxChatModelWithModel(apiKey, modelName string) model.ToolCallingChatModel {
	if strings.TrimSpace(modelName) == "" {
		modelName = "MiniMax-M2.1"
	}

	return NewHTTPChatModel(
		"https://api.minimaxi.com/v1/chat/completions",
		"Bearer "+apiKey,
		modelName,
		apiKey,
	)
}
