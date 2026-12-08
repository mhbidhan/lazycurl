package collectionio

import (
	"sort"
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"
)

type insomniaDoc struct {
	Type         string            `yaml:"type"`
	Name         string            `yaml:"name"`
	Collection   []insomniaItem    `yaml:"collection"`
	Environments insomniaEnv       `yaml:"environments"`
}

type insomniaItem struct {
	Name     string         `yaml:"name"`
	Method   string         `yaml:"method"`
	URL      string         `yaml:"url"`
	Headers  []insomniaKV   `yaml:"headers"`
	Parameters []insomniaKV `yaml:"parameters"`
	Body     insomniaBody   `yaml:"body"`
	Authentication insomniaAuth `yaml:"authentication"`
	Children []insomniaItem `yaml:"children"`
	// scripts/other fields ignored
}

type insomniaKV struct {
	Name     string `yaml:"name"`
	Value    string `yaml:"value"`
	Disabled bool   `yaml:"disabled"`
	Type     string `yaml:"type"`
}

type insomniaBody struct {
	MimeType string       `yaml:"mimeType"`
	Text     string       `yaml:"text"`
	Params   []insomniaKV `yaml:"params"`
}

type insomniaAuth struct {
	Type     string `yaml:"type"`
	Token    string `yaml:"token"`
	Username string `yaml:"username"`
	Password string `yaml:"password"`
	Key      string `yaml:"key"`
	Value    string `yaml:"value"`
	AddTo    string `yaml:"addTo"` // header/query
	Disabled bool   `yaml:"disabled"`
}

type insomniaEnv struct {
	Name            string           `yaml:"name"`
	Data            map[string]any   `yaml:"data"`
	SubEnvironments []insomniaSubEnv `yaml:"subEnvironments"`
	IsPrivate       bool             `yaml:"isPrivate"`
}

type insomniaSubEnv struct {
	Name string         `yaml:"name"`
	Data map[string]any `yaml:"data"`
}

func DecodeInsomnia(data []byte) (Result, error) {
	var doc insomniaDoc
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return Result{}, fmt.Errorf("parse insomnia collection: %w", err)
	}
	if strings.TrimSpace(doc.Type) != "collection.insomnia.rest/5.0" {
		// content detection may have already routed here by extension; still validate.
		return Result{}, fmt.Errorf("unsupported insomnia type %q", doc.Type)
	}
	warnings := []string{}
	name := strings.TrimSpace(doc.Name)
	if name == "" {
		name = "Imported collection"
		warnings = append(warnings, "collection name missing; used \"Imported collection\"")
	}
	nodes, nodeWarnings := decodeInsomniaItems(doc.Collection, "")
	warnings = append(warnings, nodeWarnings...)
	envs, envWarnings := decodeInsomniaEnvironments(doc.Environments)
	warnings = append(warnings, envWarnings...)
	return Result{Collection: Collection{Name: name, Nodes: nodes, Environments: envs}, Warnings: dedupeWarnings(warnings)}, nil
}

func decodeInsomniaItems(items []insomniaItem, path string) ([]Node, []string) {
	out := make([]Node, 0, len(items))
	warnings := []string{}
	for i, item := range items {
		name := strings.TrimSpace(item.Name)
		isFolder := len(item.Children) > 0 || (strings.TrimSpace(item.Method) == "" && strings.TrimSpace(item.URL) == "" && (item.Body.MimeType != "" || len(item.Headers) > 0 || len(item.Parameters) > 0))
		if name == "" {
			if isFolder {
				name = fmt.Sprintf("Imported folder %d", i+1)
			} else {
				name = fmt.Sprintf("Imported request %d", i+1)
			}
			warnings = append(warnings, fmt.Sprintf("item name missing; used %q", name))
		}
		itemPath := joinPath(path, name)
		if len(item.Children) > 0 {
			children, childWarnings := decodeInsomniaItems(item.Children, itemPath)
			warnings = append(warnings, childWarnings...)
			out = append(out, Node{Name: name, Type: NodeDirectory, Children: children})
			continue
		}
		// treat as request if it has method/url or looks like request
		if strings.TrimSpace(item.Method) == "" && strings.TrimSpace(item.URL) == "" && item.Body.MimeType == "" && len(item.Headers) == 0 && len(item.Parameters) == 0 && item.Authentication.Type == "" {
			warnings = append(warnings, fmt.Sprintf("%s: item had no request data; skipped", itemPath))
			continue
		}
		req, reqWarnings := decodeInsomniaRequest(item, itemPath)
		warnings = append(warnings, reqWarnings...)
		out = append(out, Node{Name: name, Type: NodeRequest, Request: &req})
	}
	return out, warnings
}

func decodeInsomniaRequest(item insomniaItem, path string) (Request, []string) {
	warnings := []string{}
	method := strings.ToUpper(strings.TrimSpace(item.Method))
	if method == "" {
		method = "GET"
	}
	rawURL, queryFromURL := splitURLQuery(strings.TrimSpace(item.URL))
	req := Request{Method: method, URL: rawURL, BodyType: "none", BodyRawType: "json"}
	for _, h := range item.Headers {
		req.Headers = append(req.Headers, Field{Key: h.Name, Value: h.Value, Type: defaultText(h.Type), Enabled: !h.Disabled})
	}
	req.Query = append(req.Query, queryFromURL...)
	for _, p := range item.Parameters {
		req.Query = append(req.Query, Field{Key: p.Name, Value: p.Value, Type: defaultText(p.Type), Enabled: !p.Disabled})
	}
	warnings = append(warnings, applyInsomniaBody(&req, item.Body, path)...)
	warnings = append(warnings, applyInsomniaAuth(&req, item.Authentication, path)...)
	return req, warnings
}

func applyInsomniaBody(req *Request, body insomniaBody, path string) []string {
	warnings := []string{}
	mime := strings.ToLower(strings.TrimSpace(body.MimeType))
	switch {
	case mime == "":
		// no body
	case strings.Contains(mime, "json") || mime == "application/json":
		req.BodyType = "raw"
		req.BodyRawType = "json"
		req.Body = body.Text
	case strings.Contains(mime, "x-www-form-urlencoded"):
		req.BodyType = "x-www-form-urlencoded"
		for _, p := range body.Params {
			req.BodyURLEncoded = append(req.BodyURLEncoded, Field{Key: p.Name, Value: p.Value, Type: defaultText(p.Type), Enabled: !p.Disabled})
		}
	case strings.Contains(mime, "form-data") || strings.Contains(mime, "multipart"):
		req.BodyType = "form-data"
		for _, p := range body.Params {
			typ := defaultText(p.Type)
			if strings.EqualFold(p.Type, "file") {
				typ = "file"
			}
			req.BodyFormData = append(req.BodyFormData, Field{Key: p.Name, Value: p.Value, Type: typ, Enabled: !p.Disabled})
		}
	case strings.HasPrefix(mime, "text/") || mime == "application/xml":
		req.BodyType = "raw"
		req.BodyRawType = "text"
		req.Body = body.Text
	default:
		if strings.TrimSpace(body.Text) != "" || len(body.Params) > 0 {
			req.BodyType = "raw"
			req.BodyRawType = "text"
			req.Body = body.Text
			warnings = append(warnings, fmt.Sprintf("%s: unknown body mime %q imported as raw text", path, body.MimeType))
		}
	}
	return warnings
}

func applyInsomniaAuth(req *Request, auth insomniaAuth, path string) []string {
	if auth.Disabled || strings.TrimSpace(auth.Type) == "" || strings.EqualFold(auth.Type, "none") {
		return nil
	}
	switch strings.ToLower(strings.TrimSpace(auth.Type)) {
	case "bearer":
		return addAuthHeader(req, "Authorization", "Bearer "+auth.Token, path)
	case "basic":
		if strings.Contains(auth.Username, "{{") || strings.Contains(auth.Password, "{{") {
			return []string{fmt.Sprintf("%s: basic auth with template variables was skipped", path)}
		}
		return addAuthHeader(req, "Authorization", "Basic "+basicAuth(auth.Username, auth.Password), path)
	case "apikey":
		name := strings.TrimSpace(auth.Key)
		if name == "" {
			name = "X-API-Key"
		}
		if strings.ToLower(strings.TrimSpace(auth.AddTo)) == "queryparams" || strings.ToLower(strings.TrimSpace(auth.AddTo)) == "query" {
			if hasField(req.Query, name) {
				return []string{fmt.Sprintf("%s: api key auth not added because query param %q already exists", path, name)}
			}
			req.Query = append(req.Query, Field{Key: name, Value: auth.Value, Type: "text", Enabled: true})
			return nil
		}
		return addAuthHeader(req, name, auth.Value, path)
	default:
		return []string{fmt.Sprintf("%s: unsupported auth type %q was skipped", path, auth.Type)}
	}
}

func decodeInsomniaEnvironments(env insomniaEnv) ([]Environment, []string) {
	warnings := []string{}
	out := []Environment{}
	// base env
	baseName := strings.TrimSpace(env.Name)
	hasBase := baseName != "" || len(env.Data) > 0 || len(env.SubEnvironments) > 0
	if baseName == "" {
		baseName = "Base Environment"
	}
	if hasBase {
		vars, w := mapToVariables(env.Data)
		warnings = append(warnings, prefixWarnings("environment "+baseName, w)...)
		out = append(out, Environment{Name: baseName, Variables: vars})
	}
	for i, sub := range env.SubEnvironments {
		name := strings.TrimSpace(sub.Name)
		if name == "" {
			name = "Imported environment"
			if i > 0 {
				name = fmt.Sprintf("Imported environment %d", i+1)
			}
			warnings = append(warnings, fmt.Sprintf("sub-environment name missing; used %q", name))
		}
		vars, w := mapToVariables(sub.Data)
		warnings = append(warnings, prefixWarnings("environment "+name, w)...)
		out = append(out, Environment{Name: name, Variables: vars})
	}
	if len(out) == 0 {
		return nil, warnings
	}
	return out, warnings
}

func mapToVariables(data map[string]any) ([]Variable, []string) {
	if len(data) == 0 {
		return nil, nil
	}
	// preserve deterministic order by sorting keys (YAML map order is lost in Go map)
	keys := make([]string, 0, len(data))
	for k := range data {
		keys = append(keys, k)
	}
	sortStrings(keys)
	vars := make([]Variable, 0, len(keys))
	warnings := []string{}
	for _, k := range keys {
		v := data[k]
		s, ok := scalarString(v)
		if !ok {
			warnings = append(warnings, fmt.Sprintf("variable %q has non-scalar value; skipped", k))
			continue
		}
		key := strings.TrimSpace(k)
		if key == "" {
			warnings = append(warnings, "environment variable with empty key was skipped")
			continue
		}
		vars = append(vars, Variable{Key: key, Value: s})
	}
	return vars, warnings
}

func scalarString(v any) (string, bool) {
	switch x := v.(type) {
	case nil:
		return "", true
	case string:
		return x, true
	case bool:
		if x {
			return "true", true
		}
		return "false", true
	case int, int64, int32, float64, float32, uint, uint64, uint32:
		return fmt.Sprint(x), true
	default:
		return "", false
	}
}

func sortStrings(s []string) {
	sort.Strings(s)
}
