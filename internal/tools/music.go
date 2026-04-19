package tools

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/Lint/soul-melody/internal/httpx"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
)

// MusicTool generates music using MiniMax Music API.
type MusicTool struct {
	apiKey    string
	endpoint  string
	outputDir string
	client    *http.Client
}

// NewMusicTool creates a new MusicTool.
func NewMusicTool(apiKey string) *MusicTool {
	return &MusicTool{
		apiKey:    apiKey,
		endpoint:  "https://api.minimax.io/v1/music_generation",
		outputDir: "./outputs",
		client:    &http.Client{Timeout: 120 * time.Second},
	}
}

func (m *MusicTool) Info(ctx context.Context) (*schema.ToolInfo, error) {
	return &schema.ToolInfo{
		Name: "generate_music",
		Desc: "根据歌词和/或描述生成音乐。支持中文和英文。Examples:\n- 生成一首忧伤的独立民谣\n- Create a upbeat jazz song for cafe\n- 帮我写一首关于咖啡馆的歌",
		ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
			"prompt": {
				Desc:     "音乐风格描述，如：Indie folk, melancholic, introspective, longing, solitary walk, coffee shop",
				Type:     schema.String,
				Required: false,
			},
			"lyrics": {
				Desc:     "歌词，带 [verse], [chorus], [bridge] 标记，如：[verse]\nStreetlights flicker, the night breeze sighs\n[chorus]\nPushing the wooden door...",
				Type:     schema.String,
				Required: false,
			},
		}),
	}, nil
}

func (m *MusicTool) InvokableRun(ctx context.Context, arguments string, opts ...tool.Option) (string, error) {
	type musicParams struct {
		Prompt string `json:"prompt,omitempty"`
		Lyrics string `json:"lyrics,omitempty"`
	}

	params := &musicParams{}
	if err := json.Unmarshal([]byte(arguments), params); err != nil {
		return "", fmt.Errorf("failed to parse arguments: %w", err)
	}

	if params.Prompt == "" && params.Lyrics == "" {
		return "", fmt.Errorf("至少需要提供 prompt 或 lyrics")
	}

	// 调用 MiniMax Music API
	reqBody := map[string]interface{}{
		"model": "music-2.6",
		"audio_setting": map[string]interface{}{
			"sample_rate": 44100,
			"bitrate":     256000,
			"format":      "mp3",
		},
	}
	if params.Prompt != "" {
		reqBody["prompt"] = params.Prompt
	}
	if params.Lyrics != "" {
		reqBody["lyrics"] = params.Lyrics
	}

	reqBytes, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, m.endpoint, bytes.NewReader(reqBytes))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+m.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := m.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to call music API: %w", err)
	}
	defer resp.Body.Close()

	if err := httpx.CheckResponse(resp, "music API"); err != nil {
		return "", err
	}

	type musicResponse struct {
		Data struct {
			Audio  string `json:"audio"`
			Status int    `json:"status"`
		} `json:"data"`
		ExtraInfo struct {
			MusicDuration int `json:"music_duration"`
		} `json:"extra_info"`
		BaseResp struct {
			StatusCode int    `json:"status_code"`
			StatusMsg  string `json:"status_msg"`
		} `json:"base_resp"`
	}

	var musicResp musicResponse
	if err := json.NewDecoder(resp.Body).Decode(&musicResp); err != nil {
		return "", fmt.Errorf("failed to decode response: %w", err)
	}

	if musicResp.BaseResp.StatusCode != 0 {
		return "", fmt.Errorf("music API error: %s", musicResp.BaseResp.StatusMsg)
	}
	if musicResp.Data.Audio == "" {
		return "", fmt.Errorf("music API returned empty audio data")
	}

	// 解码 hex 音频数据
	audioBytes, err := hex.DecodeString(musicResp.Data.Audio)
	if err != nil {
		return "", fmt.Errorf("failed to decode audio: %w", err)
	}

	// 保存到文件
	if err := os.MkdirAll(m.outputDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create output dir: %w", err)
	}

	filename := fmt.Sprintf("music_%d.mp3", time.Now().UnixMilli())
	outputPath := filepath.Join(m.outputDir, filename)
	if err := os.WriteFile(outputPath, audioBytes, 0644); err != nil {
		return "", fmt.Errorf("failed to write audio file: %w", err)
	}

	durationSec := float64(musicResp.ExtraInfo.MusicDuration) / 1000.0
	return fmt.Sprintf("音乐已生成！\n文件: %s\n时长: %.1f 秒", outputPath, durationSec), nil
}
