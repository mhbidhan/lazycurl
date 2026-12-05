package store

import (
	"encoding/json"
	"sort"
	"strings"

	"gorm.io/gorm"
)

// KeyValueField is one row in a structured params/headers/body form.
type KeyValueField struct {
	Key     string `json:"key"`
	Value   string `json:"value"`
	Type    string `json:"type,omitempty"`
	Enabled bool   `json:"enabled"`
}

// UnmarshalJSON defaults Enabled to true when it is omitted.
func (f *KeyValueField) UnmarshalJSON(data []byte) error {
	type alias struct {
		Key     string `json:"key"`
		Value   string `json:"value"`
		Type    string `json:"type,omitempty"`
		Enabled *bool  `json:"enabled"`
	}
	var a alias
	if err := json.Unmarshal(data, &a); err != nil {
		return err
	}
	f.Key = a.Key
	f.Value = a.Value
	f.Type = a.Type
	if a.Enabled == nil {
		f.Enabled = true
	} else {
		f.Enabled = *a.Enabled
	}
	if f.Type == "" {
		f.Type = "text"
	}
	return nil
}

// MarshalJSON keeps Enabled explicit.
func (f KeyValueField) MarshalJSON() ([]byte, error) {
	type alias struct {
		Key     string `json:"key"`
		Value   string `json:"value"`
		Type    string `json:"type,omitempty"`
		Enabled bool   `json:"enabled"`
	}
	if f.Type == "" {
		f.Type = "text"
	}
	return json.Marshal(alias(f))
}

// Request holds HTTP-specific data for a request node. Keeping it separate from
// Node avoids duplicating request state in the tree.
type Request struct {
	gorm.Model

	Method  string
	URL     string
	Headers string // JSON-encoded []KeyValueField
	Query   string // JSON-encoded []KeyValueField

	BodyType       string // none, form-data, x-www-form-urlencoded, raw, binary
	BodyRawType    string // json, text, html
	Body           string // raw text body, or binary file path when BodyType=binary
	BodyFormData   string // JSON-encoded []KeyValueField
	BodyURLEncoded string // JSON-encoded []KeyValueField

	PreRequestScript  string
	PostRequestScript string
}

// TableName names the table GORM maps requests to.
func (*Request) TableName() string {
	return "requests"
}

// NewRequest builds a request ready to save.
func NewRequest(method string) *Request {
	if method == "" {
		method = "GET"
	}
	return &Request{Method: method, BodyType: "none"}
}

// SaveRequest inserts or updates a request, assigning an ID on insert.
func SaveRequest(db *gorm.DB, req *Request) error {
	NormalizeRequest(req)
	return db.Save(req).Error
}

// GetRequest returns one live request by id.
func GetRequest(db *gorm.DB, id uint) (*Request, error) {
	var req Request
	err := db.First(&req, id).Error
	if err != nil {
		return nil, err
	}
	NormalizeRequest(&req)
	return &req, nil
}

// DeleteRequest removes a request by id.
func DeleteRequest(db *gorm.DB, id uint) error {
	return db.Delete(&Request{}, id).Error
}

// ParseKeyValueFields accepts legacy map JSON or new array JSON.
func ParseKeyValueFields(raw string) ([]KeyValueField, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return []KeyValueField{}, nil
	}
	var arr []KeyValueField
	if err := json.Unmarshal([]byte(raw), &arr); err == nil {
		for i := range arr {
			if arr[i].Type == "" {
				arr[i].Type = "text"
			}
		}
		return arr, nil
	}
	var m map[string]string
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		return nil, err
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	fields := make([]KeyValueField, 0, len(keys))
	for _, k := range keys {
		fields = append(fields, KeyValueField{Key: k, Value: m[k], Type: "text", Enabled: true})
	}
	return fields, nil
}

// MarshalKeyValueFields serializes key/value rows.
func MarshalKeyValueFields(fields []KeyValueField) string {
	if fields == nil {
		fields = []KeyValueField{}
	}
	for i := range fields {
		if fields[i].Type == "" {
			fields[i].Type = "text"
		}
	}
	b, err := json.Marshal(fields)
	if err != nil {
		return "[]"
	}
	return string(b)
}

// NormalizeRequest applies defaults and migrates legacy formats.
func NormalizeRequest(req *Request) {
	if req == nil {
		return
	}
	if req.BodyType == "" {
		if req.Body == "" {
			req.BodyType = "none"
		} else {
			req.BodyType = "raw"
			if req.BodyRawType == "" {
				req.BodyRawType = "json"
			}
		}
	}
	if req.BodyType == "raw" && req.BodyRawType == "" {
		req.BodyRawType = "json"
	}
	normalizeField := func(raw string) string {
		if strings.TrimSpace(raw) == "" {
			return raw
		}
		fields, err := ParseKeyValueFields(raw)
		if err != nil {
			return raw
		}
		return MarshalKeyValueFields(fields)
	}
	req.Headers = normalizeField(req.Headers)
	req.Query = normalizeField(req.Query)
	req.BodyFormData = normalizeField(req.BodyFormData)
	req.BodyURLEncoded = normalizeField(req.BodyURLEncoded)
}
