package bootstrap

import (
	"context"
	"testing"
)

func TestLoadRejectsMissingAPIKey(t *testing.T) {
	_, err := Load(context.Background(), Config{
		SessionServiceURL: "http://session-service",
	})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestLoadRejectsMissingSessionServiceURL(t *testing.T) {
	_, err := Load(context.Background(), Config{
		APIKey: "token",
	})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestLoadDefaultsSessionID(t *testing.T) {
	app, err := Load(context.Background(), Config{
		APIKey:            "token",
		SessionServiceURL: "http://session-service",
		SpecPath:          "testdata/missing.json",
	})
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	if app.SessionID != "default" {
		t.Fatalf("expected default session id, got %q", app.SessionID)
	}
	if app.Runtime == nil {
		t.Fatal("expected runtime to be initialized")
	}
	if err := app.Cleanup(context.Background()); err != nil {
		t.Fatalf("Cleanup returned error: %v", err)
	}
}
