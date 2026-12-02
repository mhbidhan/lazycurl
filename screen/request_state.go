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

func (s *RequestScreen) isDirty() bool {
	return len(s.temp) > 0
}

func (s *RequestScreen) kvFieldName() string {
	switch s.focus.Tab {
	case TabParams:
		return "query"
	case TabHeaders:
		return "headers"
	case TabBody:
		switch s.effective("bodyType") {
		case "form-data":
			return "bodyFormData"
		case "x-www-form-urlencoded":
			return "bodyURLEncoded"
		}
	}
	return ""
}

func (s *RequestScreen) currentKVRows() []store.KeyValueField {
	field := s.kvFieldName()
	if field == "" {
		return nil
	}
	rows, _ := store.ParseKeyValueFields(s.effective(field))
	return rows
}

func (s *RequestScreen) setKVRows(field string, rows []store.KeyValueField) {
	s.temp[field] = store.MarshalKeyValueFields(rows)
}

func (s *RequestScreen) kvSelectedIndex() int {
	field := s.kvFieldName()
	if field == "" {
		return 0
	}
	if s.kvSelected == nil {
		s.kvSelected = make(map[string]int)
	}
	return s.kvSelected[field]
}

func (s *RequestScreen) setKVSelected(idx int) {
	field := s.kvFieldName()
	if field == "" {
		return
	}
	if s.kvSelected == nil {
		s.kvSelected = make(map[string]int)
	}
	s.kvSelected[field] = idx
}
