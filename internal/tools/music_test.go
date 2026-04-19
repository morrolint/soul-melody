package tools

import (
	"context"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMusicToolInvokableRunSuccess(t *testing.T) {
	audioHex := hex.EncodeToString([]byte("fake mp3"))
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":{"audio":"` + audioHex + `","status":0},"extra_info":{"music_duration":3500},"base_resp":{"status_code":0,"status_msg":"ok"}}`))
	}))
	defer server.Close()

	outputDir := t.TempDir()
	tool := NewMusicTool("token")
	tool.endpoint = server.URL
	tool.outputDir = outputDir
	tool.client = server.Client()

	result, err := tool.InvokableRun(context.Background(), `{"prompt":"indie folk"}`)
	if err != nil {
		t.Fatalf("InvokableRun returned error: %v", err)
	}
	if !strings.Contains(result, "音乐已生成") {
		t.Fatalf("unexpected result: %s", result)
	}

	files, err := os.ReadDir(outputDir)
	if err != nil {
		t.Fatalf("ReadDir returned error: %v", err)
	}
	if len(files) != 1 {
		t.Fatalf("expected one output file, got %d", len(files))
	}

	content, err := os.ReadFile(filepath.Join(outputDir, files[0].Name()))
	if err != nil {
		t.Fatalf("ReadFile returned error: %v", err)
	}
	if string(content) != "fake mp3" {
		t.Fatalf("unexpected output content: %q", string(content))
	}
}

func TestMusicToolInvokableRunReturnsAPIError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
		_, _ = w.Write([]byte(`{"message":"upstream unavailable"}`))
	}))
	defer server.Close()

	tool := NewMusicTool("token")
	tool.endpoint = server.URL
	tool.outputDir = t.TempDir()
	tool.client = server.Client()

	_, err := tool.InvokableRun(context.Background(), `{"prompt":"indie folk"}`)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "upstream unavailable") {
		t.Fatalf("expected upstream error message, got: %v", err)
	}
}
