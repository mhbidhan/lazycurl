package screen

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/mhbidhan/lazycurl/store"
	"github.com/mhbidhan/lazycurl/variable"
)

func (s *RequestScreen) buildRequest() (*http.Request, error) {
	resolver, err := variable.NewResolver(s.environment)
	if err != nil {
		return nil, err
	}
	var missing []string
	seenMissing := map[string]struct{}{}
	resolve := func(text string) string {
		out, miss := resolver.Resolve(text)
		for _, name := range miss {
			if _, ok := seenMissing[name]; ok {
				continue
			}
			seenMissing[name] = struct{}{}
			missing = append(missing, name)
		}
		return out
	}
	resolveRows := func(field string) ([]store.KeyValueField, error) {
		rows, err := store.ParseKeyValueFields(s.effective(field))
		if err != nil {
			return nil, err
		}
		resolved := make([]store.KeyValueField, 0, len(rows))
		for _, row := range rows {
			if !row.Enabled {
				continue
			}
			row.Key = resolve(row.Key)
			row.Value = resolve(row.Value)
			if strings.TrimSpace(row.Key) == "" {
				continue
			}
			resolved = append(resolved, row)
		}
		return resolved, nil
	}

	method := strings.ToUpper(strings.TrimSpace(s.effective("method")))
	if method == "" {
		return nil, errors.New("method is required")
	}
	rawURL := strings.TrimSpace(resolve(s.effective("url")))

	headerRows, err := resolveRows("headers")
	if err != nil {
		return nil, errors.New("invalid headers")
	}
	queryRows, err := resolveRows("query")
	if err != nil {
		return nil, errors.New("invalid params")
	}

	bodyType := s.effective("bodyType")
	if bodyType == "" {
		bodyType = "none"
	}
	rawBody := ""
	var urlEncodedRows []store.KeyValueField
	var formDataRows []store.KeyValueField
	binaryPath := ""
	switch bodyType {
	case "raw":
		rawBody = resolve(s.effective("body"))
	case "x-www-form-urlencoded":
		urlEncodedRows, err = resolveRows("bodyURLEncoded")
		if err != nil {
			return nil, errors.New("invalid body")
		}
	case "binary":
		binaryPath = strings.TrimSpace(resolve(s.effective("body")))
	case "form-data":
		formDataRows, err = resolveRows("bodyFormData")
		if err != nil {
			return nil, errors.New("invalid body")
		}
	}

	if len(missing) > 0 {
		return nil, fmt.Errorf("undefined variables: %s", strings.Join(missing, ", "))
	}

	if rawURL == "" {
		return nil, errors.New("url is required")
	}
	parsed, err := url.Parse(rawURL)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return nil, errors.New("invalid url")
	}

	q := parsed.Query()
	for _, row := range queryRows {
		q.Add(row.Key, row.Value)
	}
	parsed.RawQuery = q.Encode()

	req, err := http.NewRequest(method, parsed.String(), nil)
	if err != nil {
		return nil, err
	}
	for _, row := range headerRows {
		req.Header.Add(row.Key, row.Value)
	}

	hasContentType := false
	for k := range req.Header {
		if strings.EqualFold(k, "Content-Type") {
			hasContentType = true
			break
		}
	}

	switch bodyType {
	case "none":
		req.Body = nil
		req.ContentLength = 0
	case "raw":
		if rawBody != "" {
			req.Body = io.NopCloser(bytes.NewBufferString(rawBody))
		}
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
		for _, row := range urlEncodedRows {
			vals.Add(row.Key, row.Value)
		}
		req.Body = io.NopCloser(strings.NewReader(vals.Encode()))
		if !hasContentType {
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		}
	case "binary":
		if binaryPath == "" {
			return nil, errors.New("binary path is required")
		}
		data, err := os.ReadFile(binaryPath)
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
		for _, row := range formDataRows {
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
