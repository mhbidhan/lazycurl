package collectionio

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Format identifies a supported collection exchange format.
type Format string

const (
	FormatPostmanV21  Format = "postman-v2.1"
	FormatInsomniaV5  Format = "insomnia-v5"
	FormatUnknown     Format = "unknown"
)

// NodeType distinguishes folders from requests in an imported tree.
type NodeType string

const (
	NodeDirectory NodeType = "directory"
	NodeRequest   NodeType = "request"
)

// Collection is a normalized imported/exported collection.
type Collection struct {
	Name         string
	Nodes        []Node
	Environments []Environment
}

// Node is a folder or request in import order.
type Node struct {
	Name     string
	Type     NodeType
	Children []Node
	Request  *Request
}

// Request is a normalized HTTP request.
type Request struct {
	Method         string
	URL            string
	Headers        []Field
	Query          []Field
	BodyType       string
	BodyRawType    string
	Body           string
	BodyFormData   []Field
	BodyURLEncoded []Field
}

// Field is a key/value row.
type Field struct {
	Key     string
	Value   string
	Type    string
	Enabled bool
}

// Environment is a named variable set.
type Environment struct {
	Name      string
	Variables []Variable
}

// Variable is one environment variable.
type Variable struct {
	Key   string
	Value string
}

// Result is the outcome of an import decode.
type Result struct {
	Collection Collection
	Warnings   []string
}

// DetectFormat inspects content first, then falls back to file extension.
// Extension is only used when content is not confidently recognized.
func DetectFormat(name string, data []byte) Format {
	if f := detectByContent(data); f != FormatUnknown {
		return f
	}
	return detectByExtension(name)
}

func detectByContent(data []byte) Format {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 {
		return FormatUnknown
	}
	if trimmed[0] == '{' || trimmed[0] == '[' {
		var v map[string]any
		if err := json.Unmarshal(trimmed, &v); err == nil {
			if looksLikePostman(v) {
				return FormatPostmanV21
			}
		}
	}
	if looksLikeInsomniaYAML(string(trimmed)) {
		return FormatInsomniaV5
	}
	return FormatUnknown
}

func looksLikePostman(v map[string]any) bool {
	_, hasInfo := v["info"]
	_, hasItem := v["item"]
	if hasInfo && hasItem {
		return true
	}
	info, ok := v["info"].(map[string]any)
	if !ok {
		return false
	}
	schema, _ := info["schema"].(string)
	return strings.Contains(schema, "schema.getpostman.com/json/collection/v2")
}

func looksLikeInsomniaYAML(s string) bool {
	// Content-first lightweight check; full parse happens in decoder.
	for _, line := range strings.Split(s, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "type:") {
			value := strings.TrimSpace(strings.TrimPrefix(line, "type:"))
			value = strings.Trim(value, "\"'")
			return value == "collection.insomnia.rest/5.0"
		}
		// If first meaningful key is not type, keep scanning a bit.
	}
	// Fallback: look anywhere for the exact type marker.
	return strings.Contains(s, "collection.insomnia.rest/5.0")
}

func detectByExtension(name string) Format {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".json":
		return FormatPostmanV21
	case ".yaml", ".yml":
		return FormatInsomniaV5
	default:
		return FormatUnknown
	}
}

// ReadFile reads a whole file for import.
func ReadFile(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return data, nil
}

// WriteFileAtomic writes data to a temp file beside target then renames it.
// The target's parent directory must already exist.
func WriteFileAtomic(path string, data []byte) error {
	dir := filepath.Dir(path)
	info, err := os.Stat(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("directory does not exist: %s", dir)
		}
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("not a directory: %s", dir)
	}

	tmp, err := os.CreateTemp(dir, ".lazycurl-export-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpName)
		}
	}()

	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		return err
	}
	cleanup = false
	return nil
}

// Decode decodes collection data by detected format.
func Decode(name string, data []byte) (Result, error) {
	format := DetectFormat(name, data)
	switch format {
	case FormatPostmanV21:
		return DecodePostman(data)
	case FormatInsomniaV5:
		return DecodeInsomnia(data)
	default:
		return Result{}, errors.New("unsupported collection format")
	}
}
