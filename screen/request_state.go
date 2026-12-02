package screen

import "github.com/mhbidhan/lazycurl/store"

const (
	modeNormal = iota
	modeEdit
	modeCommand
)

func (s *RequestScreen) effective(field string) string {
	if v, ok := s.temp[field]; ok {
		return v
	}
	switch field {
	case "method":
		return s.request.Method
	case "url":
		return s.request.URL
	case "bodyType":
		return s.request.BodyType
	case "bodyRawType":
		return s.request.BodyRawType
	case "body":
		return s.request.Body
	case "bodyFormData":
		return s.request.BodyFormData
	case "bodyURLEncoded":
		return s.request.BodyURLEncoded
	case "headers":
		return s.request.Headers
	case "query":
		return s.request.Query
	}
	return ""
}

func (s *RequestScreen) currentKVRows() []store.KeyValueField {
	field := s.requestChrome.KVField()
	if field == "" {
		return nil
	}
	rows, _ := store.ParseKeyValueFields(s.effective(field))
	return rows
}

func (s *RequestScreen) setKVRows(field string, rows []store.KeyValueField) {
	s.temp[field] = store.MarshalKeyValueFields(rows)
}
