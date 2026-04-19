package runtime

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/Lint/soul-melody/internal/httpx"
)

// HTTPSessionStore talks to a remote session service over HTTP.
// Contract:
// - GET    /sessions/{id}    -> 200 with Session JSON, 404 if missing
// - PUT    /sessions/{id}    -> 200/204 after storing Session JSON request body
// - DELETE /sessions/{id}    -> 200/204 after clearing session history
type HTTPSessionStore struct {
	baseURL string
	client  *http.Client
}

func NewHTTPSessionStore(baseURL string) *HTTPSessionStore {
	return &HTTPSessionStore{
		baseURL: strings.TrimRight(baseURL, "/"),
		client:  &http.Client{Timeout: 15 * time.Second},
	}
}

func (s *HTTPSessionStore) Load(ctx context.Context, sessionID string) (*Session, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.sessionURL(sessionID), nil)
	if err != nil {
		return nil, fmt.Errorf("create load session request: %w", err)
	}

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("load session: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, ErrSessionNotFound
	}
	if err := httpx.CheckResponse(resp, "session store"); err != nil {
		return nil, err
	}

	var session Session
	if err := json.NewDecoder(resp.Body).Decode(&session); err != nil {
		return nil, fmt.Errorf("decode session response: %w", err)
	}
	return &session, nil
}

func (s *HTTPSessionStore) Save(ctx context.Context, session *Session) error {
	body, err := json.Marshal(session)
	if err != nil {
		return fmt.Errorf("marshal session: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPut, s.sessionURL(session.ID), bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("create save session request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.client.Do(req)
	if err != nil {
		return fmt.Errorf("save session: %w", err)
	}
	defer resp.Body.Close()

	return httpx.CheckResponse(resp, "session store")
}

func (s *HTTPSessionStore) Reset(ctx context.Context, sessionID string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, s.sessionURL(sessionID), nil)
	if err != nil {
		return fmt.Errorf("create reset session request: %w", err)
	}

	resp, err := s.client.Do(req)
	if err != nil {
		return fmt.Errorf("reset session: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil
	}
	return httpx.CheckResponse(resp, "session store")
}

func (s *HTTPSessionStore) sessionURL(sessionID string) string {
	return s.baseURL + "/sessions/" + url.PathEscape(sessionID)
}
