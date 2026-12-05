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

	"github.com/mhbidhan/lazycurl/script"
)

func buildHTTPRequest(req script.Request) (*http.Request, error) {
	method := strings.ToUpper(strings.TrimSpace(req.Method))
	if method == "" {
		return nil, errors.New("method is required")
	}
	rawURL := strings.TrimSpace(req.URL)
	if rawURL == "" {
		return nil, errors.New("url is required")
	}
	parsed, err := url.Parse(rawURL)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return nil, errors.New("invalid url")
	}

	q := parsed.Query()
	for _, row := range req.Params {
		if row.Enabled && strings.TrimSpace(row.Key) != "" {
			q.Add(row.Key, row.Value)
		}
	}
	parsed.RawQuery = q.Encode()

	httpReq, err := http.NewRequest(method, parsed.String(), nil)
	if err != nil {
		return nil, err
	}
	for _, row := range req.Headers {
		if row.Enabled && strings.TrimSpace(row.Key) != "" {
			httpReq.Header.Add(row.Key, row.Value)
		}
	}

	hasContentType := false
	for k := range httpReq.Header {
		if strings.EqualFold(k, "Content-Type") {
			hasContentType = true
			break
		}
	}

	bodyType := req.BodyType
	if bodyType == "" {
		bodyType = "none"
	}
	switch bodyType {
	case "none":
		httpReq.Body = nil
		httpReq.ContentLength = 0
	case "raw":
		if req.Body != "" {
			httpReq.Body = io.NopCloser(bytes.NewBufferString(req.Body))
		}
		rawType := req.BodyRawType
		if rawType == "" {
			rawType = "json"
		}
		if !hasContentType {
			switch rawType {
			case "json":
				httpReq.Header.Set("Content-Type", "application/json")
			case "text":
				httpReq.Header.Set("Content-Type", "text/plain; charset=utf-8")
			case "html":
				httpReq.Header.Set("Content-Type", "text/html; charset=utf-8")
			}
		}
	case "x-www-form-urlencoded":
		vals := url.Values{}
		for _, row := range req.URLEncoded {
			if row.Enabled && strings.TrimSpace(row.Key) != "" {
				vals.Add(row.Key, row.Value)
			}
		}
		httpReq.Body = io.NopCloser(strings.NewReader(vals.Encode()))
		if !hasContentType {
			httpReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		}
	case "binary":
		path := strings.TrimSpace(req.Body)
		if path == "" {
			return nil, errors.New("binary path is required")
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		httpReq.Body = io.NopCloser(bytes.NewReader(data))
		if !hasContentType {
			httpReq.Header.Set("Content-Type", "application/octet-stream")
		}
	case "form-data":
		var buf bytes.Buffer
		writer := multipart.NewWriter(&buf)
		for _, row := range req.FormData {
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
		httpReq.Body = io.NopCloser(bytes.NewReader(buf.Bytes()))
		if !hasContentType {
			httpReq.Header.Set("Content-Type", writer.FormDataContentType())
		}
	}
	return httpReq, nil
}

func (s *RequestScreen) buildRequest() (*http.Request, error) {
	prepared, err := s.prepareRequest()
	if err != nil {
		return nil, err
	}
	return buildHTTPRequest(prepared)
}

func (s *RequestScreen) executeRequest() tea.Cmd {
	if s.running {
		return nil
	}
	prepared, err := s.prepareRequest()
	if err != nil {
		s.err = err
		s.response = nil
		s.message = "Error: " + err.Error()
		s.syncChromes()
		return nil
	}

	s.runID++
	runID := s.runID
	s.running = true
	s.err = nil
	s.response = nil
	s.preScriptLogs = nil
	s.preScriptErr = nil
	s.postScriptLogs = nil
	s.postScriptErr = nil
	preScript := s.effective("preScript")
	postScript := s.effective("postScript")

	parentCtx, cancel := context.WithCancel(context.Background())
	s.cancel = cancel
	s.runCtx = parentCtx

	if strings.TrimSpace(preScript) == "" {
		s.message = "Running..."
		s.syncChromes()
		httpCtx, httpCancel := context.WithTimeout(parentCtx, 30*time.Second)
		_ = httpCancel
		return s.httpRequestCmd(runID, httpCtx, prepared, postScript, s.scriptEnv())
	}

	s.message = "Running pre-request script..."
	s.syncChromes()
	runner := s.scriptRunner
	env := s.scriptEnv()
	reqCopy := prepared
	return func() tea.Msg {
		result, err := runner.Run(parentCtx, preScript, script.Input{Phase: script.PhasePre, Env: env, Request: reqCopy})
		return PreScriptFinishedMsg{RunID: runID, Result: result, Err: err}
	}
}

func (s *RequestScreen) httpRequestCmd(runID int, ctx context.Context, prepared script.Request, postScript string, env map[string]string) tea.Cmd {
	runner := s.scriptRunner
	return func() tea.Msg {
		req, err := buildHTTPRequest(prepared)
		if err != nil {
			return RequestFinishedMsg{RunID: runID, Err: err}
		}
		start := time.Now()
		resp, err := http.DefaultClient.Do(req.WithContext(ctx))
		duration := time.Since(start)
		if err != nil {
			return RequestFinishedMsg{RunID: runID, Err: err, Duration: duration.String()}
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		msg := RequestFinishedMsg{
			RunID:      runID,
			StatusCode: resp.StatusCode,
			Status:     resp.Status,
			Headers:    resp.Header.Clone(),
			Cookies:    resp.Cookies(),
			Body:       string(body),
			Duration:   duration.String(),
		}

		if strings.TrimSpace(postScript) == "" {
			return msg
		}
		sr := scriptResponseFromHTTP(resp, string(body), duration.String(), resp.Cookies())
		result, postErr := runner.Run(context.Background(), postScript, script.Input{Phase: script.PhasePost, Env: env, Request: prepared, Response: &sr})
		msg.PostLogs = append([]string{}, result.Logs...)
		msg.PostScriptErr = postErr
		if postErr == nil {
			msg.PostEnv = result.Env
			msg.PostResponse = result.Response
		}
		return msg
	}
}
