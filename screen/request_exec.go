package screen

import (
	"bytes"
	"context"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/mhbidhan/lazycurl/store"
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
	headerRows, err := store.ParseKeyValueFields(s.effective("headers"))
	if err != nil {
		return nil, errors.New("invalid headers")
	}
	queryRows, err := store.ParseKeyValueFields(s.effective("query"))
	if err != nil {
		return nil, errors.New("invalid params")
	}
	for _, row := range queryRows {
		if row.Enabled && strings.TrimSpace(row.Key) != "" {
			q.Add(row.Key, row.Value)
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
	for _, row := range headerRows {
		if row.Enabled && strings.TrimSpace(row.Key) != "" {
			req.Header.Add(row.Key, row.Value)
		}
	}

	// Detect user Content-Type case-insensitively.
	hasContentType := false
	for k := range req.Header {
		if strings.EqualFold(k, "Content-Type") {
			hasContentType = true
			break
		}
	}

	bodyType := s.effective("bodyType")
	if bodyType == "" {
		bodyType = "none"
	}
	switch bodyType {
	case "none":
		req.Body = nil
		req.ContentLength = 0
	case "raw":
		rawType := s.effective("bodyRawType")
		if rawType == "" {
			rawType = "json"
		}
		if !hasContentType {
			switch rawType {
			case "json":
				req.Header.Set("Content-Type", "application/json")
			case "text":
				req.Header.Set("Content-Type", "text/plain; charset=utf-8")
			case "html":
				req.Header.Set("Content-Type", "text/html; charset=utf-8")
			}
		}
	case "x-www-form-urlencoded":
		vals := url.Values{}
		rows, _ := store.ParseKeyValueFields(s.effective("bodyURLEncoded"))
		for _, row := range rows {
			if row.Enabled && strings.TrimSpace(row.Key) != "" {
				vals.Add(row.Key, row.Value)
			}
		}
		req.Body = io.NopCloser(strings.NewReader(vals.Encode()))
		if !hasContentType {
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		}
	case "binary":
		path := strings.TrimSpace(s.effective("body"))
		if path == "" {
			return nil, errors.New("binary path is required")
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		req.Body = io.NopCloser(bytes.NewReader(data))
		if !hasContentType {
			req.Header.Set("Content-Type", "application/octet-stream")
		}
	case "form-data":
		var buf bytes.Buffer
		writer := multipart.NewWriter(&buf)
		rows, _ := store.ParseKeyValueFields(s.effective("bodyFormData"))
		for _, row := range rows {
			if !row.Enabled || strings.TrimSpace(row.Key) == "" {
				continue
			}
			if row.Type == "file" {
				f, err := os.Open(row.Value)
				if err != nil {
					return nil, err
				}
				part, err := writer.CreateFormFile(row.Key, row.Value)
				if err != nil {
					f.Close()
					return nil, err
				}
				_, _ = io.Copy(part, f)
				f.Close()
			} else {
				_ = writer.WriteField(row.Key, row.Value)
			}
		}
		writer.Close()
		req.Body = io.NopCloser(bytes.NewReader(buf.Bytes()))
		if !hasContentType {
			req.Header.Set("Content-Type", writer.FormDataContentType())
		}
	}
	_ = body
	return req, nil
}

func (s *RequestScreen) executeRequest() tea.Cmd {
	if s.running {
		return nil
	}
	req, err := s.buildRequest()
	if err != nil {
		s.err = err
		s.response = nil
		s.message = "Error: " + err.Error()
		s.syncChromes()
		return nil
	}
	s.running = true
	s.err = nil
	s.response = nil
	s.message = "Running..."
	s.syncChromes()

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
