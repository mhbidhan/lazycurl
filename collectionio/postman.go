package collectionio

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/url"
	"sort"
	"strings"
)

const postmanSchemaV21 = "https://schema.getpostman.com/json/collection/v2.1.0/collection.json"

type postmanCollection struct {
	Info     postmanInfo       `json:"info"`
	Item     []postmanItem     `json:"item"`
	Auth     *postmanAuth      `json:"auth"`
	Variable []postmanVariable `json:"variable"`
	Event    []any             `json:"event"`
}

type postmanInfo struct {
	Name   string `json:"name"`
	Schema string `json:"schema"`
}

type postmanItem struct {
	Name        string        `json:"name"`
	Item        []postmanItem `json:"item"`
	Request     *postmanRequestRaw `json:"request"`
	Auth        *postmanAuth  `json:"auth"`
	Event       []any         `json:"event"`
	Response    []any         `json:"response"`
}

type postmanRequestRaw struct {
	Method string          `json:"method"`
	URL    json.RawMessage `json:"url"`
	Header json.RawMessage `json:"header"`
	Body   *postmanBody    `json:"body"`
	Auth   *postmanAuth    `json:"auth"`
	Description any         `json:"description"`
}

type postmanURL struct {
	Raw   string         `json:"raw"`
	Query []postmanField `json:"query"`
}

type postmanField struct {
	Key     string `json:"key"`
	Value   string `json:"value"`
	Type    string `json:"type"`
	Disabled bool  `json:"disabled"`
}

type postmanBody struct {
	Mode       string         `json:"mode"`
	Raw        string         `json:"raw"`
	URLEncoded []postmanField `json:"urlencoded"`
	FormData   []postmanField `json:"formdata"`
	Options    *postmanBodyOptions `json:"options"`
	File       map[string]any `json:"file"`
	GraphQL    map[string]any `json:"graphql"`
}

type postmanBodyOptions struct {
	Raw *struct {
		Language string `json:"language"`
	} `json:"raw"`
}

type postmanAuth struct {
	Type   string            `json:"type"`
	Bearer []postmanAuthAttr `json:"bearer"`
	Basic  []postmanAuthAttr `json:"basic"`
	Apikey []postmanAuthAttr `json:"apikey"`
}

type postmanAuthAttr struct {
	Key   string `json:"key"`
	Value any    `json:"value"`
	Type  string `json:"type"`
}

type postmanVariable struct {
	Key      string `json:"key"`
	Value    any    `json:"value"`
	Disabled bool   `json:"disabled"`
	Type     string `json:"type"`
}

func DecodePostman(data []byte) (Result, error) {
	var c postmanCollection
	if err := json.Unmarshal(data, &c); err != nil {
		return Result{}, fmt.Errorf("parse postman collection: %w", err)
	}
	if c.Info.Name == "" && len(c.Item) == 0 && c.Info.Schema == "" {
		// might still be postman-ish but empty; allow
	}
	warnings := []string{}
	name := strings.TrimSpace(c.Info.Name)
	if name == "" {
		name = "Imported collection"
		warnings = append(warnings, "collection name missing; used \"Imported collection\"")
	}
	if len(c.Event) > 0 {
		warnings = append(warnings, "collection scripts/events were skipped")
	}
	if c.Auth != nil && !isNoAuth(c.Auth) {
		// collection-level auth may be applied to requests; don't warn globally unless unsupported.
	}

	nodes, nodeWarnings := decodePostmanItems(c.Item, c.Auth, "")
	warnings = append(warnings, nodeWarnings...)

	envs, envWarnings := decodePostmanVariables(c.Variable)
	warnings = append(warnings, envWarnings...)

	return Result{Collection: Collection{Name: name, Nodes: nodes, Environments: envs}, Warnings: dedupeWarnings(warnings)}, nil
}

func decodePostmanItems(items []postmanItem, inheritedAuth *postmanAuth, path string) ([]Node, []string) {
	nodes := make([]Node, 0, len(items))
	warnings := []string{}
	for i, item := range items {
		name := strings.TrimSpace(item.Name)
		if name == "" {
			if len(item.Item) > 0 || item.Request == nil {
				name = fmt.Sprintf("Imported folder %d", i+1)
			} else {
				name = fmt.Sprintf("Imported request %d", i+1)
			}
			warnings = append(warnings, fmt.Sprintf("item name missing; used %q", name))
		}
		itemPath := joinPath(path, name)
		if len(item.Event) > 0 {
			warnings = append(warnings, fmt.Sprintf("%s: scripts/events were skipped", itemPath))
		}
		if len(item.Response) > 0 {
			warnings = append(warnings, fmt.Sprintf("%s: saved responses were skipped", itemPath))
		}
		if len(item.Item) > 0 {
			children, childWarnings := decodePostmanItems(item.Item, pickAuth(item.Auth, inheritedAuth), itemPath)
			warnings = append(warnings, childWarnings...)
			if item.Request != nil {
				warnings = append(warnings, fmt.Sprintf("%s: folder item also had request data; request was skipped", itemPath))
			}
			nodes = append(nodes, Node{Name: name, Type: NodeDirectory, Children: children})
			continue
		}
		if item.Request == nil {
			warnings = append(warnings, fmt.Sprintf("%s: item had no request; skipped", itemPath))
			continue
		}
		req, reqWarnings := decodePostmanRequest(*item.Request, pickAuth(item.Auth, inheritedAuth), itemPath)
		warnings = append(warnings, reqWarnings...)
		nodes = append(nodes, Node{Name: name, Type: NodeRequest, Request: &req})
	}
	return nodes, warnings
}

func decodePostmanRequest(r postmanRequestRaw, auth *postmanAuth, path string) (Request, []string) {
	warnings := []string{}
	auth = pickAuth(r.Auth, auth)
	method := strings.ToUpper(strings.TrimSpace(r.Method))
	if method == "" {
		method = "GET"
	}
	rawURL, queryFromURL, urlWarnings := decodePostmanURL(r.URL)
	warnings = append(warnings, prefixWarnings(path, urlWarnings)...)

	headers, headerWarnings := decodePostmanFields(r.Header, "header")
	warnings = append(warnings, prefixWarnings(path, headerWarnings)...)

	query := append([]Field{}, queryFromURL...)
	// Postman URL.query is authoritative when present; we already got it.

	req := Request{
		Method:      method,
		URL:         rawURL,
		Headers:     headers,
		Query:       query,
		BodyType:    "none",
		BodyRawType: "json",
	}

	if r.Body != nil {
		bodyWarnings := applyPostmanBody(&req, *r.Body, path)
		warnings = append(warnings, bodyWarnings...)
	}

	authWarnings := applyPostmanAuth(&req, auth, path)
	warnings = append(warnings, authWarnings...)

	// Ensure enabled defaults
	for i := range req.Headers {
		if req.Headers[i].Type == "" {
			req.Headers[i].Type = "text"
		}
	}
	for i := range req.Query {
		if req.Query[i].Type == "" {
			req.Query[i].Type = "text"
		}
	}
	return req, warnings
}

func decodePostmanURL(raw json.RawMessage) (string, []Field, []string) {
	warnings := []string{}
	if len(raw) == 0 || string(raw) == "null" {
		return "", nil, nil
	}
	// string URL
	var s string
	if err := json.Unmarshal(raw, &s); err == nil {
		u, q := splitURLQuery(s)
		return u, q, nil
	}
	var obj postmanURL
	if err := json.Unmarshal(raw, &obj); err != nil {
		return "", nil, []string{"url could not be parsed; left empty"}
	}
	rawURL := strings.TrimSpace(obj.Raw)
	query := make([]Field, 0, len(obj.Query))
	for _, f := range obj.Query {
		query = append(query, Field{Key: f.Key, Value: f.Value, Type: "text", Enabled: !f.Disabled})
	}
	if rawURL == "" {
		// no raw available; keep empty rather than guessing
		return "", query, nil
	}
	// If raw contains query and explicit query rows also exist, prefer explicit rows and strip raw query.
	if len(obj.Query) > 0 {
		if u, err := url.Parse(rawURL); err == nil {
			u.RawQuery = ""
			u.Fragment = ""
			rawURL = u.String()
		}
	} else {
		// no explicit query rows: parse from raw
		u, q := splitURLQuery(rawURL)
		rawURL = u
		query = q
	}
	_ = warnings
	return rawURL, query, nil
}

func splitURLQuery(raw string) (string, []Field) {
	u, err := url.Parse(raw)
	if err != nil {
		return raw, nil
	}
	q := u.Query()
	if len(q) == 0 {
		return raw, nil
	}
	keys := make([]string, 0, len(q))
	for k := range q {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	fields := []Field{}
	for _, k := range keys {
		for _, v := range q[k] {
			fields = append(fields, Field{Key: k, Value: v, Type: "text", Enabled: true})
		}
	}
	u.RawQuery = ""
	return u.String(), fields
}

func decodePostmanFields(raw json.RawMessage, kind string) ([]Field, []string) {
	if len(raw) == 0 || string(raw) == "null" {
		return nil, nil
	}
	var fields []postmanField
	if err := json.Unmarshal(raw, &fields); err != nil {
		return nil, []string{kind + " could not be parsed; skipped"}
	}
	out := make([]Field, 0, len(fields))
	for _, f := range fields {
		out = append(out, Field{Key: f.Key, Value: f.Value, Type: defaultText(f.Type), Enabled: !f.Disabled})
	}
	return out, nil
}

func applyPostmanBody(req *Request, body postmanBody, path string) []string {
	warnings := []string{}
	switch strings.ToLower(strings.TrimSpace(body.Mode)) {
	case "", "none":
		req.BodyType = "none"
	case "raw":
		req.BodyType = "raw"
		lang := ""
		if body.Options != nil && body.Options.Raw != nil {
			lang = strings.ToLower(strings.TrimSpace(body.Options.Raw.Language))
		}
		if lang == "json" {
			req.BodyRawType = "json"
		} else {
			req.BodyRawType = "text"
		}
		req.Body = body.Raw
	case "urlencoded":
		req.BodyType = "x-www-form-urlencoded"
		for _, f := range body.URLEncoded {
			req.BodyURLEncoded = append(req.BodyURLEncoded, Field{Key: f.Key, Value: f.Value, Type: defaultText(f.Type), Enabled: !f.Disabled})
		}
	case "formdata":
		req.BodyType = "form-data"
		for _, f := range body.FormData {
			typ := defaultText(f.Type)
			if strings.ToLower(f.Type) == "file" {
				typ = "file"
			}
			req.BodyFormData = append(req.BodyFormData, Field{Key: f.Key, Value: f.Value, Type: typ, Enabled: !f.Disabled})
		}
	case "file":
		req.BodyType = "binary"
		if body.File != nil {
			if src, ok := body.File["src"].(string); ok {
				req.Body = src
			}
		}
		warnings = append(warnings, fmt.Sprintf("%s: binary body file content was not imported; path/reference preserved when present", path))
	case "graphql":
		req.BodyType = "raw"
		req.BodyRawType = "json"
		b, _ := json.Marshal(body.GraphQL)
		if len(body.GraphQL) > 0 {
			req.Body = string(b)
			warnings = append(warnings, fmt.Sprintf("%s: graphql body imported as raw JSON", path))
		}
	default:
		req.BodyType = "none"
		warnings = append(warnings, fmt.Sprintf("%s: unsupported body mode %q was skipped", path, body.Mode))
	}
	return warnings
}

func applyPostmanAuth(req *Request, auth *postmanAuth, path string) []string {
	if auth == nil || isNoAuth(auth) {
		return nil
	}
	switch strings.ToLower(strings.TrimSpace(auth.Type)) {
	case "bearer":
		token := authAttrValue(auth.Bearer, "token")
		return addAuthHeader(req, "Authorization", "Bearer "+token, path)
	case "basic":
		user := authAttrValue(auth.Basic, "username")
		pass := authAttrValue(auth.Basic, "password")
		if strings.Contains(user, "{{") || strings.Contains(pass, "{{") {
			return []string{fmt.Sprintf("%s: basic auth with template variables was skipped", path)}
		}
		// basic header value
		creds := basicAuth(user, pass)
		return addAuthHeader(req, "Authorization", "Basic "+creds, path)
	case "apikey":
		keyName := authAttrValue(auth.Apikey, "key")
		value := authAttrValue(auth.Apikey, "value")
		in := strings.ToLower(strings.TrimSpace(authAttrValue(auth.Apikey, "in")))
		if keyName == "" {
			keyName = "X-API-Key"
		}
		if in == "query" {
			if hasField(req.Query, keyName) {
				return []string{fmt.Sprintf("%s: api key auth not added because query param %q already exists", path, keyName)}
			}
			req.Query = append(req.Query, Field{Key: keyName, Value: value, Type: "text", Enabled: true})
			return nil
		}
		// default header
		return addAuthHeader(req, keyName, value, path)
	default:
		return []string{fmt.Sprintf("%s: unsupported auth type %q was skipped", path, auth.Type)}
	}
}

func addAuthHeader(req *Request, key, value, path string) []string {
	if hasField(req.Headers, key) {
		return []string{fmt.Sprintf("%s: auth not added because header %q already exists", path, key)}
	}
	req.Headers = append(req.Headers, Field{Key: key, Value: value, Type: "text", Enabled: true})
	return nil
}

func hasField(fields []Field, key string) bool {
	for _, f := range fields {
		if strings.EqualFold(strings.TrimSpace(f.Key), strings.TrimSpace(key)) {
			return true
		}
	}
	return false
}

func authAttrValue(attrs []postmanAuthAttr, key string) string {
	for _, a := range attrs {
		if strings.EqualFold(a.Key, key) {
			if a.Value == nil { return "" }
			return fmt.Sprint(a.Value)
		}
	}
	return ""
}

func isNoAuth(auth *postmanAuth) bool {
	if auth == nil {
		return true
	}
	t := strings.ToLower(strings.TrimSpace(auth.Type))
	return t == "" || t == "noauth"
}

func pickAuth(item, inherited *postmanAuth) *postmanAuth {
	if item != nil && !isNoAuth(item) {
		return item
	}
	if item != nil && strings.EqualFold(strings.TrimSpace(item.Type), "noauth") {
		return item
	}
	return inherited
}

func decodePostmanVariables(vars []postmanVariable) ([]Environment, []string) {
	warnings := []string{}
	if len(vars) == 0 {
		return nil, nil
	}
	outVars := []Variable{}
	seen := map[string]struct{}{}
	for _, v := range vars {
		if v.Disabled {
			warnings = append(warnings, fmt.Sprintf("collection variable %q was skipped because it is disabled", v.Key))
			continue
		}
		key := strings.TrimSpace(v.Key)
		if key == "" {
			warnings = append(warnings, "collection variable with empty key was skipped")
			continue
		}
		if _, ok := seen[key]; ok {
			warnings = append(warnings, fmt.Sprintf("collection variable %q duplicated; later value skipped", key))
			continue
		}
		seen[key] = struct{}{}
		val := ""
		if v.Value != nil { val = fmt.Sprint(v.Value) }
		outVars = append(outVars, Variable{Key: key, Value: val})
	}
	if len(outVars) == 0 {
		return nil, warnings
	}
	return []Environment{{Name: "Collection Variables", Variables: outVars}}, warnings
}

func basicAuth(user, pass string) string {
	return base64Encode(user + ":" + pass)
}

func defaultText(t string) string {
	if strings.TrimSpace(t) == "" {
		return "text"
	}
	return t
}

func joinPath(base, name string) string {
	if base == "" {
		return name
	}
	return base + " / " + name
}

func prefixWarnings(path string, warnings []string) []string {
	if len(warnings) == 0 {
		return nil
	}
	out := make([]string, 0, len(warnings))
	for _, w := range warnings {
		if path == "" {
			out = append(out, w)
		} else {
			out = append(out, path+": "+w)
		}
	}
	return out
}

func base64Encode(s string) string {
	return base64.StdEncoding.EncodeToString([]byte(s))
}

func dedupeWarnings(in []string) []string {
	seen := map[string]struct{}{}
	out := []string{}
	for _, w := range in {
		w = strings.TrimSpace(w)
		if w == "" {
			continue
		}
		if _, ok := seen[w]; ok {
			continue
		}
		seen[w] = struct{}{}
		out = append(out, w)
	}
	return out
}
