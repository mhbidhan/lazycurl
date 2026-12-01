package screen

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

func (s *RequestScreen) buildRequest() (*http.Request, error) {
	method := strings.ToUpper(strings.TrimSpace(s.effective("method")))
	if method == "" {
		return nil, errors.New("method is required")
	}
	rawURL := strings.TrimSpace(s.effective("url"))
	if rawURL == "" {
		return nil, errors.New("url is required")
	}
	parsed, err := url.Parse(rawURL)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return nil, errors.New("invalid url")
	}

	// Apply query params.
	q := parsed.Query()
	headers := map[string]string{}
	if raw := strings.TrimSpace(s.effective("headers")); raw != "" {
		if err := json.Unmarshal([]byte(raw), &headers); err != nil {
			return nil, errors.New("invalid headers")
		}
	}
	if raw := strings.TrimSpace(s.effective("query")); raw != "" {
		var params map[string]string
		if err := json.Unmarshal([]byte(raw), &params); err != nil {
			return nil, errors.New("invalid params")
		}
		for k, v := range params {
			q.Set(k, v)
		}
	}
	parsed.RawQuery = q.Encode()

	var body io.Reader
	if b := s.effective("body"); b != "" {
		body = bytes.NewBufferString(b)
	}
	req, err := http.NewRequest(method, parsed.String(), body)
	if err != nil {
		return nil, err
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	return req, nil
}

func (s *RequestScreen) executeRequest() tea.Cmd {
	if s.running {
		return nil
	}
	req, err := s.buildRequest()
	if err != nil {
		s.message = "Error: " + err.Error()
		return nil
	}
	s.running = true
	s.err = nil
	s.response = nil
	s.message = "Running..."

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	s.cancel = cancel

	return func() tea.Msg {
		start := time.Now()
		resp, err := http.DefaultClient.Do(req.WithContext(ctx))
		duration := time.Since(start)
		if err != nil {
			return RequestFinishedMsg{Err: err, Duration: duration.String()}
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		return RequestFinishedMsg{
			StatusCode: resp.StatusCode,
			Status:     resp.Status,
			Headers:    resp.Header.Clone(),
			Cookies:    resp.Cookies(),
			Body:       string(body),
			Duration:   duration.String(),
		}
	}
}
