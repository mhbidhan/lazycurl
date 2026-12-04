package curl

import (
	"encoding/base64"
	"fmt"
	"net/url"
	"sort"
	"strings"

	"github.com/mhbidhan/lazycurl/store"
)

// Parse converts a curl command into a normalized request. It never executes
// shell syntax or reads files; only --data-binary @path and form file rows are
// represented as paths.
func Parse(command string) (store.Request, error) {
	tokens, err := tokenize(command)
	if err != nil {
		return store.Request{}, err
	}
	if len(tokens) == 0 {
		return store.Request{}, fmt.Errorf("empty curl command")
	}
	if tokens[0] == "curl" {
		tokens = tokens[1:]
	}
	if len(tokens) == 0 {
		return store.Request{}, fmt.Errorf("missing URL")
	}

	req := store.NewRequest("GET")
	req.BodyType = "none"

	var rawURL string
	var explicitMethod string
	var rawParts []string
	var binaryPath string
	var hasRaw bool
	var hasURLEncoded bool
	var hasFormData bool
	var hasBinary bool
	endOfOptions := false
	var headers []store.KeyValueField
	var query []store.KeyValueField
	var formData []store.KeyValueField
	var urlEncoded []store.KeyValueField

	for i := 0; i < len(tokens); i++ {
		tok := tokens[i]
		if endOfOptions || !isFlag(tok) {
			if rawURL != "" {
				return store.Request{}, fmt.Errorf("unexpected argument %q", tok)
			}
			rawURL = tok
			continue
		}
		if tok == "--" {
			endOfOptions = true
			continue
		}

		flag, inlineValue, hasInline := splitFlagValue(tok)
		if isNoopFlag(flag) {
			continue
		}

		value := inlineValue
		hasValue := hasInline
		if !hasValue && flagRequiresValue(flag) {
			if i+1 >= len(tokens) {
				return store.Request{}, fmt.Errorf("missing value for %s", flag)
			}
			i++
			value = tokens[i]
			hasValue = true
		}
		_ = hasValue

		switch flag {
		case "-X", "--request":
			explicitMethod = strings.ToUpper(strings.TrimSpace(value))
			if explicitMethod == "" {
				return store.Request{}, fmt.Errorf("missing HTTP method")
			}
		case "-H", "--header":
			name, val, ok := splitHeader(value)
			if !ok {
				return store.Request{}, fmt.Errorf("invalid header %q", value)
			}
			addHeader(&headers, name, val)
		case "-d", "--data", "--data-raw":
			if strings.HasPrefix(value, "@") {
				return store.Request{}, fmt.Errorf("unsupported data construct %q; use --data-binary @file for files", value)
			}
			rawParts = append(rawParts, value)
			hasRaw = true
		case "--data-binary":
			if strings.HasPrefix(value, "@") {
				path := strings.TrimPrefix(value, "@")
				if path == "" {
					return store.Request{}, fmt.Errorf("missing file after --data-binary @")
				}
				binaryPath = path
				hasBinary = true
			} else {
				rawParts = append(rawParts, value)
				hasRaw = true
			}
		case "--data-urlencode":
			name, val, ok := splitURLEncoded(value)
			if !ok {
				return store.Request{}, fmt.Errorf("unsupported --data-urlencode %q", value)
			}
			urlEncoded = append(urlEncoded, store.KeyValueField{Key: name, Value: val, Type: "text", Enabled: true})
			hasURLEncoded = true
		case "-F", "--form":
			name, val, ok := splitForm(value)
			if !ok {
				return store.Request{}, fmt.Errorf("unsupported form field %q", value)
			}
			typ := "text"
			if strings.HasPrefix(val, "@") {
				typ = "file"
				val = strings.TrimPrefix(val, "@")
				if val == "" {
					return store.Request{}, fmt.Errorf("missing file after @ in form field")
				}
			}
			formData = append(formData, store.KeyValueField{Key: name, Value: val, Type: typ, Enabled: true})
			hasFormData = true
		case "--form-string":
			name, val, ok := splitForm(value)
			if !ok {
				return store.Request{}, fmt.Errorf("unsupported form field %q", value)
			}
			formData = append(formData, store.KeyValueField{Key: name, Value: val, Type: "text", Enabled: true})
			hasFormData = true
		case "-u", "--user":
			name, pass, _ := strings.Cut(value, ":")
			auth := base64.StdEncoding.EncodeToString([]byte(name + ":" + pass))
			addHeaderIfAbsent(&headers, "Authorization", "Basic "+auth)
		case "-b", "--cookie":
			addHeaderIfAbsent(&headers, "Cookie", value)
		case "--url":
			if rawURL != "" {
				return store.Request{}, fmt.Errorf("unexpected argument %q", rawURL)
			}
			rawURL = value
		default:
			return store.Request{}, fmt.Errorf("unknown curl flag %s", flag)
		}
	}

	if rawURL == "" {
		return store.Request{}, fmt.Errorf("missing URL")
	}

	bodyKinds := 0
	if hasRaw {
		bodyKinds++
	}
	if hasURLEncoded {
		bodyKinds++
	}
	if hasFormData {
		bodyKinds++
	}
	if hasBinary {
		bodyKinds++
	}
	if bodyKinds > 1 {
		return store.Request{}, fmt.Errorf("unsupported mixed body data constructs")
	}

	parsed, err := url.Parse(rawURL)
	if err != nil {
		return store.Request{}, err
	}
	if parsed.Scheme == "" || parsed.Host == "" {
		return store.Request{}, fmt.Errorf("invalid URL %q", rawURL)
	}
	urlQuery := parsed.Query()
	queryKeys := make([]string, 0, len(urlQuery))
	for key := range urlQuery {
		queryKeys = append(queryKeys, key)
	}
	sort.Strings(queryKeys)
	for _, key := range queryKeys {
		for _, value := range urlQuery[key] {
			query = append(query, store.KeyValueField{Key: key, Value: value, Type: "text", Enabled: true})
		}
	}
	parsed.RawQuery = ""
	parsed.Fragment = ""
	req.URL = parsed.String()
	req.Headers = store.MarshalKeyValueFields(headers)
	req.Query = store.MarshalKeyValueFields(query)

	req.BodyFormData = store.MarshalKeyValueFields(formData)
	req.BodyURLEncoded = store.MarshalKeyValueFields(urlEncoded)

	switch {
	case hasBinary:
		req.BodyType = "binary"
		req.Body = binaryPath
	case hasFormData:
		req.BodyType = "form-data"
		req.BodyFormData = store.MarshalKeyValueFields(formData)
	case hasURLEncoded:
		req.BodyType = "x-www-form-urlencoded"
		req.BodyURLEncoded = store.MarshalKeyValueFields(urlEncoded)
	case hasRaw:
		req.BodyType = "raw"
		req.Body = strings.Join(rawParts, "&")
		req.BodyRawType = inferRawType(headerValue(headers, "Content-Type"), req.Body)
	default:
		req.BodyType = "none"
	}

	if explicitMethod != "" {
		req.Method = explicitMethod
	} else if bodyKinds > 0 {
		req.Method = "POST"
	} else {
		req.Method = "GET"
	}

	store.NormalizeRequest(req)
	return *req, nil
}

func isFlag(tok string) bool {
	return strings.HasPrefix(tok, "-") && tok != "-"
}

func splitFlagValue(tok string) (flag, value string, hasValue bool) {
	if strings.HasPrefix(tok, "--") {
		if name, val, ok := strings.Cut(tok, "="); ok {
			return name, val, true
		}
		return tok, "", false
	}
	return tok, "", false
}

func isNoopFlag(flag string) bool {
	switch flag {
	case "--compressed", "-L", "-k", "-s", "-v", "-i", "--http1.1", "--http2":
		return true
	}
	return false
}

func flagRequiresValue(flag string) bool {
	switch flag {
	case "-X", "--request", "-H", "--header", "-d", "--data", "--data-raw", "--data-binary", "--data-urlencode",
		"-F", "--form", "--form-string", "-u", "--user", "-b", "--cookie", "--url":
		return true
	}
	return false
}

func splitHeader(value string) (name, val string, ok bool) {
	if strings.HasPrefix(value, ";") {
		return "", "", false
	}
	if name, val, ok := strings.Cut(value, ":"); ok {
		return strings.TrimSpace(name), strings.TrimSpace(val), name != ""
	}
	if name, val, ok := strings.Cut(value, ";"); ok && name != "" {
		return strings.TrimSpace(name), val, true
	}
	return "", "", false
}

func addHeader(headers *[]store.KeyValueField, name, value string) {
	*headers = append(*headers, store.KeyValueField{Key: name, Value: value, Type: "text", Enabled: true})
}

func addHeaderIfAbsent(headers *[]store.KeyValueField, name, value string) {
	for _, row := range *headers {
		if strings.EqualFold(row.Key, name) {
			return
		}
	}
	addHeader(headers, name, value)
}

func headerValue(headers []store.KeyValueField, name string) string {
	for _, row := range headers {
		if row.Enabled && strings.EqualFold(row.Key, name) {
			return row.Value
		}
	}
	return ""
}

func splitURLEncoded(value string) (name, val string, ok bool) {
	if strings.HasPrefix(value, "@") || strings.Contains(value, "@") {
		return "", "", false
	}
	if name, val, ok := strings.Cut(value, "="); ok {
		return name, val, name != "" || val != ""
	}
	if value == "" {
		return "", "", false
	}
	return value, "", true
}

func splitForm(value string) (name, val string, ok bool) {
	if name, val, ok := strings.Cut(value, "="); ok && name != "" {
		if strings.Contains(val, ";filename=") || strings.Contains(val, ";type=") {
			return "", "", false
		}
		return name, val, true
	}
	return "", "", false
}

func inferRawType(contentType, body string) string {
	ct := strings.ToLower(contentType)
	trimmed := strings.TrimSpace(body)
	switch {
	case strings.Contains(ct, "json") || strings.HasPrefix(trimmed, "{") || strings.HasPrefix(trimmed, "["):
		return "json"
	case strings.Contains(ct, "html") || strings.HasPrefix(strings.ToLower(trimmed), "<"):
		return "html"
	default:
		return "text"
	}
}
