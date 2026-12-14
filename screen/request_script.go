package screen

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/mhbidhan/lazycurl/script"
	"github.com/mhbidhan/lazycurl/store"
	"github.com/mhbidhan/lazycurl/variable"
)

// resolvedRequest returns the effective request with variables resolved through
// the active environment. It reuses prepareRequest so export follows the same
// rules as execution and fails on the same undefined variables.
func (s *RequestScreen) resolvedRequest() (store.Request, error) {
	req := s.effectiveRequest()
	prepared, err := s.prepareRequest()
	if err != nil {
		return store.Request{}, err
	}
	req.Method = prepared.Method
	req.URL = prepared.URL
	req.Headers = store.MarshalKeyValueFields(prepared.Headers)
	req.Query = store.MarshalKeyValueFields(prepared.Params)
	req.BodyType = prepared.BodyType
	req.BodyRawType = prepared.BodyRawType
	req.Body = prepared.Body
	req.BodyFormData = store.MarshalKeyValueFields(prepared.FormData)
	req.BodyURLEncoded = store.MarshalKeyValueFields(prepared.URLEncoded)
	return req, nil
}

func (s *RequestScreen) prepareRequest() (script.Request, error) {
	resolver, err := variable.NewResolver(s.environment)
	if err != nil {
		return script.Request{}, err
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
			if row.Type == "" {
				row.Type = "text"
			}
			resolved = append(resolved, row)
		}
		return resolved, nil
	}

	method := strings.ToUpper(strings.TrimSpace(s.effective("method")))
	rawURL := strings.TrimSpace(resolve(s.effective("url")))
	headers, err := resolveRows("headers")
	if err != nil {
		return script.Request{}, errors.New("invalid headers")
	}
	params, err := resolveRows("query")
	if err != nil {
		return script.Request{}, errors.New("invalid params")
	}

	bodyType := s.effective("bodyType")
	if bodyType == "" {
		bodyType = "none"
	}
	rawBody := ""
	var urlEncodedRows []store.KeyValueField
	var formDataRows []store.KeyValueField
	switch bodyType {
	case "raw":
		rawBody = resolve(s.effective("body"))
	case "x-www-form-urlencoded":
		urlEncodedRows, err = resolveRows("bodyURLEncoded")
		if err != nil {
			return script.Request{}, errors.New("invalid body")
		}
	case "binary":
		rawBody = strings.TrimSpace(resolve(s.effective("body")))
	case "form-data":
		formDataRows, err = resolveRows("bodyFormData")
		if err != nil {
			return script.Request{}, errors.New("invalid body")
		}
	}

	if len(missing) > 0 {
		return script.Request{}, fmt.Errorf("undefined variables: %s", strings.Join(missing, ", "))
	}

	return script.Request{
		Method:      method,
		URL:         rawURL,
		Headers:     headers,
		Params:      params,
		BodyType:    bodyType,
		BodyRawType: s.effective("bodyRawType"),
		Body:        rawBody,
		FormData:    formDataRows,
		URLEncoded:  urlEncodedRows,
	}, nil
}

func (s *RequestScreen) scriptEnv() map[string]string {
	if s.environment == nil {
		return nil
	}
	vars, err := store.ParseVariables(s.environment.Variables)
	if err != nil || len(vars) == 0 {
		if err != nil {
			return map[string]string{}
		}
		return map[string]string{}
	}
	out := make(map[string]string, len(vars))
	for _, v := range vars {
		out[v.Key] = v.Value
	}
	return out
}

func (s *RequestScreen) applyScriptEnv(vars map[string]string) error {
	if s.environment == nil {
		return errors.New("no active environment")
	}
	env := *s.environment
	pairs := make([]store.EnvironmentVariable, 0, len(vars))
	for k, v := range vars {
		pairs = append(pairs, store.EnvironmentVariable{Key: k, Value: v})
	}
	env.Variables = store.MarshalVariables(pairs)
	if err := s.store.SaveEnvironment(&env); err != nil {
		return err
	}
	s.SetEnvironment(&env)
	return nil
}

func scriptResponseFromHTTP(resp *http.Response, body string, duration string, cookies []*http.Cookie) script.Response {
	headers := make(map[string][]string, len(resp.Header))
	for k, v := range resp.Header {
		cp := make([]string, len(v))
		copy(cp, v)
		headers[k] = cp
	}
	outCookies := make([]script.Cookie, 0, len(cookies))
	for _, c := range cookies {
		if c == nil {
			continue
		}
		outCookies = append(outCookies, script.Cookie{
			Name:     c.Name,
			Value:    c.Value,
			Path:     c.Path,
			Domain:   c.Domain,
			Expires:  c.Expires.Format(time.RFC3339),
			MaxAge:   c.MaxAge,
			Secure:   c.Secure,
			HttpOnly: c.HttpOnly,
		})
	}
	return script.Response{
		StatusCode: resp.StatusCode,
		Status:     resp.Status,
		Headers:    headers,
		Cookies:    outCookies,
		Body:       body,
		Duration:   duration,
	}
}

func applyScriptResponse(resp *ExecutionResponse, sr *script.Response) {
	if resp == nil || sr == nil {
		return
	}
	resp.StatusCode = sr.StatusCode
	resp.Status = sr.Status
	resp.Body = sr.Body
	resp.Duration = sr.Duration
	h := make(http.Header, len(sr.Headers))
	for k, vals := range sr.Headers {
		cp := make([]string, len(vals))
		copy(cp, vals)
		h[k] = cp
	}
	resp.Headers = h
	cookies := make([]*http.Cookie, 0, len(sr.Cookies))
	for _, c := range sr.Cookies {
		cookie := &http.Cookie{Name: c.Name, Value: c.Value, Path: c.Path, Domain: c.Domain, MaxAge: c.MaxAge, Secure: c.Secure, HttpOnly: c.HttpOnly}
		if c.Expires != "" {
			if t, err := time.Parse(time.RFC3339, c.Expires); err == nil {
				cookie.Expires = t
			}
		}
		cookies = append(cookies, cookie)
	}
	resp.Cookies = cookies
}
