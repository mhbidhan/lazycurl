package collectionio

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDetectFormat_ContentFirst(t *testing.T) {
	postman := []byte(`{"info":{"name":"x","schema":"https://schema.getpostman.com/json/collection/v2.1.0/collection.json"},"item":[]}`)
	if got := DetectFormat("x.yaml", postman); got != FormatPostmanV21 {
		t.Fatalf("expected postman by content, got %s", got)
	}
	insomnia := []byte("type: collection.insomnia.rest/5.0\nname: x\ncollection: []\n")
	if got := DetectFormat("x.json", insomnia); got != FormatInsomniaV5 {
		t.Fatalf("expected insomnia by content, got %s", got)
	}
}

func TestDetectFormat_ExtensionFallback(t *testing.T) {
	if got := DetectFormat("x.json", []byte("not json")); got != FormatPostmanV21 {
		t.Fatalf("expected json fallback, got %s", got)
	}
	if got := DetectFormat("x.yaml", []byte("no type here")); got != FormatInsomniaV5 {
		t.Fatalf("expected yaml fallback, got %s", got)
	}
}

func TestDecodePostman_Basic(t *testing.T) {
	data := []byte(`{
  "info": {"name": "My Col", "schema": "https://schema.getpostman.com/json/collection/v2.1.0/collection.json"},
  "item": [
    {"name":"Folder","item":[
      {"name":"Req","request":{"method":"POST","header":[{"key":"X","value":"1"}],"url":{"raw":"https://ex.com/api?q=1","query":[{"key":"q","value":"1"}]},"body":{"mode":"raw","raw":"{\"a\":1}","options":{"raw":{"language":"json"}}}}}
    ]}
  ],
  "variable":[{"key":"base","value":"https://ex.com"},{"key":"skip","value":"x","disabled":true}]
}`)
	res, err := DecodePostman(data)
	if err != nil {
		t.Fatal(err)
	}
	if res.Collection.Name != "My Col" {
		t.Fatalf("name: %s", res.Collection.Name)
	}
	if len(res.Collection.Nodes) != 1 || res.Collection.Nodes[0].Type != NodeDirectory {
		t.Fatalf("nodes: %#v", res.Collection.Nodes)
	}
	req := res.Collection.Nodes[0].Children[0].Request
	if req == nil || req.Method != "POST" || req.BodyType != "raw" || req.BodyRawType != "json" {
		t.Fatalf("req: %#v", req)
	}
	if req.URL != "https://ex.com/api" || len(req.Query) != 1 || req.Query[0].Key != "q" {
		t.Fatalf("url/query: %s %#v", req.URL, req.Query)
	}
	if len(res.Collection.Environments) != 1 || res.Collection.Environments[0].Name != "Collection Variables" {
		t.Fatalf("envs: %#v", res.Collection.Environments)
	}
	if len(res.Collection.Environments[0].Variables) != 1 || res.Collection.Environments[0].Variables[0].Key != "base" {
		t.Fatalf("vars: %#v", res.Collection.Environments[0].Variables)
	}
	foundSkip := false
	for _, w := range res.Warnings {
		if strings.Contains(w, "skip") && strings.Contains(w, "disabled") {
			foundSkip = true
		}
	}
	if !foundSkip {
		t.Fatalf("expected disabled var warning, got %v", res.Warnings)
	}
}

func TestDecodePostman_AuthConversion(t *testing.T) {
	data := []byte(`{"info":{"name":"C"},"item":[
		{"name":"R1","request":{"method":"GET","url":"https://ex.com","header":[{"key":"Authorization","value":"existing"}],"auth":{"type":"bearer","bearer":[{"key":"token","value":"abc"}]}}},
		{"name":"R2","request":{"method":"GET","url":"https://ex.com","auth":{"type":"basic","basic":[{"key":"username","value":"u"},{"key":"password","value":"p"}]}}},
		{"name":"R3","request":{"method":"GET","url":"https://ex.com","auth":{"type":"apikey","apikey":[{"key":"key","value":"X-Key"},{"key":"value","value":"v"},{"key":"in","value":"query"}]}}}
	]}`)
	res, err := DecodePostman(data)
	if err != nil {
		t.Fatal(err)
	}
	r1 := res.Collection.Nodes[0].Request
	if len(r1.Headers) != 1 || r1.Headers[0].Value != "existing" {
		t.Fatalf("r1 headers: %#v", r1.Headers)
	}
	r2 := res.Collection.Nodes[1].Request
	if len(r2.Headers) != 1 || !strings.HasPrefix(r2.Headers[0].Value, "Basic ") {
		t.Fatalf("r2 headers: %#v", r2.Headers)
	}
	r3 := res.Collection.Nodes[2].Request
	if len(r3.Query) != 1 || r3.Query[0].Key != "X-Key" || r3.Query[0].Value != "v" {
		t.Fatalf("r3 query: %#v", r3.Query)
	}
}

func TestDecodePostman_BasicTemplateSkipped(t *testing.T) {
	data := []byte(`{"info":{"name":"C"},"item":[{"name":"R","request":{"method":"GET","url":"https://ex.com","auth":{"type":"basic","basic":[{"key":"username","value":"{{user}}"},{"key":"password","value":"p"}]}}}]}`)
	res, err := DecodePostman(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Collection.Nodes[0].Request.Headers) != 0 {
		t.Fatalf("headers should be empty: %#v", res.Collection.Nodes[0].Request.Headers)
	}
	if len(res.Warnings) == 0 {
		t.Fatal("expected warning")
	}
}

func TestDecodeInsomnia_Basic(t *testing.T) {
	data := []byte(`type: collection.insomnia.rest/5.0
name: Ins Col
collection:
  - name: Folder
    children:
      - name: Get
        method: GET
        url: https://ex.com/api
        headers:
          - name: Accept
            value: application/json
        parameters:
          - name: q
            value: 1
        body:
          mimeType: application/json
          text: '{"ok":true}'
        authentication:
          type: bearer
          token: tok
environments:
  name: Base Environment
  data:
    base: https://ex.com
  subEnvironments:
    - name: Staging
      data:
        base: https://staging.ex.com
`)
	res, err := DecodeInsomnia(data)
	if err != nil {
		t.Fatal(err)
	}
	if res.Collection.Name != "Ins Col" {
		t.Fatalf("name: %s", res.Collection.Name)
	}
	req := res.Collection.Nodes[0].Children[0].Request
	if req == nil || req.Method != "GET" {
		t.Fatalf("req: %#v", req)
	}
	if !hasHeader(req.Headers, "Authorization", "Bearer tok") {
		t.Fatalf("headers: %#v", req.Headers)
	}
	if len(res.Collection.Environments) != 2 {
		t.Fatalf("envs: %#v", res.Collection.Environments)
	}
	if res.Collection.Environments[0].Name != "Base Environment" || res.Collection.Environments[1].Name != "Staging" {
		t.Fatalf("env names: %#v", res.Collection.Environments)
	}
}

func hasHeader(fields []Field, key, value string) bool {
	for _, f := range fields {
		if strings.EqualFold(f.Key, key) && f.Value == value {
			return true
		}
	}
	return false
}

func TestEncodePostman(t *testing.T) {
	b, err := EncodePostman(Collection{
		Name: "C",
		Nodes: []Node{{Name: "R", Type: NodeRequest, Request: &Request{Method: "get", URL: "https://ex.com", Headers: []Field{{Key: "A", Value: "B", Type: "text", Enabled: true}}}}},
		Environments: []Environment{{Name: "Active", Variables: []Variable{{Key: "b", Value: "2"}, {Key: "a", Value: "1"}}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	info := m["info"].(map[string]any)
	if info["name"] != "C" {
		t.Fatalf("name: %#v", info["name"])
	}
	vars := m["variable"].([]any)
	if len(vars) != 2 || vars[0].(map[string]any)["key"] != "a" {
		t.Fatalf("vars: %#v", vars)
	}
}

func TestWriteFileAtomic(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "out.json")
	if err := WriteFileAtomic(target, []byte("hello")); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(target)
	if string(b) != "hello" {
		t.Fatalf("got %q", string(b))
	}
	// parent missing
	err := WriteFileAtomic(filepath.Join(dir, "missing", "out.json"), []byte("x"))
	if err == nil {
		t.Fatal("expected error")
	}
}
