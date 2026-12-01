package screen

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
	case "body":
		return s.request.Body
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
