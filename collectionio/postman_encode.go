package collectionio

import (
	"encoding/json"
	"net/url"
	"sort"
	"strings"
)

type postmanOutCollection struct {
	Info     postmanOutInfo        `json:"info"`
	Item     []postmanOutItem      `json:"item"`
	Variable []postmanOutVariable  `json:"variable,omitempty"`
}

type postmanOutInfo struct {
	Name   string `json:"name"`
	Schema string `json:"schema"`
}

type postmanOutItem struct {
	Name    string            `json:"name"`
	Item    []postmanOutItem  `json:"item,omitempty"`
	Request *postmanOutRequest `json:"request,omitempty"`
}

type postmanOutRequest struct {
	Method string        `json:"method"`
	Header []postmanOutField `json:"header,omitempty"`
	URL    postmanOutURL `json:"url"`
	Body   *postmanOutBody `json:"body,omitempty"`
}

type postmanOutURL struct {
	Raw   string            `json:"raw"`
	Query []postmanOutField `json:"query,omitempty"`
}

type postmanOutField struct {
	Key     string `json:"key"`
	Value   string `json:"value"`
	Type    string `json:"type,omitempty"`
	Disabled bool  `json:"disabled,omitempty"`
}

type postmanOutBody struct {
	Mode       string            `json:"mode"`
	Raw        string            `json:"raw,omitempty"`
	URLEncoded []postmanOutField `json:"urlencoded,omitempty"`
	FormData   []postmanOutField `json:"formdata,omitempty"`
	Options    *postmanBodyOptions `json:"options,omitempty"`
	File       map[string]any    `json:"file,omitempty"`
}

type postmanOutVariable struct {
	Key   string `json:"key"`
	Value string `json:"value"`
	Type  string `json:"type"`
}

func EncodePostman(c Collection) ([]byte, error) {
	out := postmanOutCollection{
		Info: postmanOutInfo{Name: c.Name, Schema: postmanSchemaV21},
		Item: encodePostmanItems(c.Nodes),
	}
	// active env exported as collection variable rows (sorted by key), omit variable when none.
	// Caller should place active env as first/only env to export? We'll handle in screen/store layer by passing only active env.
	// But spec says "active env exported as collection variable rows (sorted by key), omit `variable` when none; omit auth (headers only); never write scripts into Postman events."
	// We will export variables from c.Environments[0] if present and marked as active by caller; easier: caller sets Environments to just the active one.
	if len(c.Environments) > 0 {
		vars := make([]Variable, 0)
		for _, env := range c.Environments {
			vars = append(vars, env.Variables...)
		}
		// sort by key
		sort.Slice(vars, func(i, j int) bool { return vars[i].Key < vars[j].Key })
		for _, v := range vars {
			out.Variable = append(out.Variable, postmanOutVariable{Key: v.Key, Value: v.Value, Type: "string"})
		}
	}
	b, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		return nil, err
	}
	b = append(b, '\n')
	return b, nil
}

func encodePostmanItems(nodes []Node) []postmanOutItem {
	items := make([]postmanOutItem, 0, len(nodes))
	for _, n := range nodes {
		switch n.Type {
		case NodeDirectory:
			items = append(items, postmanOutItem{Name: n.Name, Item: encodePostmanItems(n.Children)})
		case NodeRequest:
			if n.Request == nil {
				continue
			}
			items = append(items, postmanOutItem{Name: n.Name, Request: encodePostmanRequest(*n.Request)})
		}
	}
	return items
}

func encodePostmanRequest(r Request) *postmanOutRequest {
	method := strings.ToUpper(strings.TrimSpace(r.Method))
	if method == "" {
		method = "GET"
	}
	headers := make([]postmanOutField, 0, len(r.Headers))
	for _, f := range r.Headers {
		headers = append(headers, postmanOutField{Key: f.Key, Value: f.Value, Type: emptyDefault(f.Type, "text"), Disabled: !f.Enabled})
	}
	query := make([]postmanOutField, 0, len(r.Query))
	for _, f := range r.Query {
		query = append(query, postmanOutField{Key: f.Key, Value: f.Value, Disabled: !f.Enabled})
	}
	rawURL := r.URL
	if len(query) > 0 {
		// include query in raw for Postman convenience
		if u, err := url.Parse(rawURL); err == nil {
			q := u.Query()
			for _, f := range r.Query {
				if f.Enabled {
					q.Add(f.Key, f.Value)
				} else {
					// include disabled too? Postman keeps them; but raw usually reflects enabled. Keep simple.
					q.Add(f.Key, f.Value)
				}
			}
			u.RawQuery = q.Encode()
			rawURL = u.String()
		} else if rawURL != "" {
			// fallback
			rawURL = rawURL
		}
	}
	out := &postmanOutRequest{
		Method: method,
		Header: headers,
		URL:    postmanOutURL{Raw: rawURL, Query: query},
	}
	body := encodePostmanBody(r)
	if body != nil {
		out.Body = body
	}
	return out
}

func encodePostmanBody(r Request) *postmanOutBody {
	switch r.BodyType {
	case "none", "":
		return nil
	case "raw":
		lang := r.BodyRawType
		if lang == "" {
			lang = "text"
		}
		return &postmanOutBody{Mode: "raw", Raw: r.Body, Options: &postmanBodyOptions{Raw: &struct {
			Language string `json:"language"`
		}{Language: lang}}}
	case "x-www-form-urlencoded":
		fields := make([]postmanOutField, 0, len(r.BodyURLEncoded))
		for _, f := range r.BodyURLEncoded {
			fields = append(fields, postmanOutField{Key: f.Key, Value: f.Value, Type: emptyDefault(f.Type, "text"), Disabled: !f.Enabled})
		}
		return &postmanOutBody{Mode: "urlencoded", URLEncoded: fields}
	case "form-data":
		fields := make([]postmanOutField, 0, len(r.BodyFormData))
		for _, f := range r.BodyFormData {
			fields = append(fields, postmanOutField{Key: f.Key, Value: f.Value, Type: emptyDefault(f.Type, "text"), Disabled: !f.Enabled})
		}
		return &postmanOutBody{Mode: "formdata", FormData: fields}
	case "binary":
		return &postmanOutBody{Mode: "file", File: map[string]any{"src": r.Body}}
	default:
		return nil
	}
}

func emptyDefault(v, def string) string {
	if strings.TrimSpace(v) == "" {
		return def
	}
	return v
}
