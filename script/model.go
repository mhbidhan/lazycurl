package script

import "github.com/mhbidhan/lazycurl/store"

// Phase identifies which script is running.
type Phase string

const (
	PhasePre  Phase = "pre"
	PhasePost Phase = "post"
)

// Request is the script-visible request DTO.
type Request struct {
	Method      string                 `json:"method"`
	URL         string                 `json:"url"`
	Headers     []store.KeyValueField  `json:"headers"`
	Params      []store.KeyValueField  `json:"params"`
	BodyType    string                 `json:"bodyType"`
	BodyRawType string                 `json:"bodyRawType"`
	Body        string                 `json:"body"`
	FormData    []store.KeyValueField  `json:"formData"`
	URLEncoded  []store.KeyValueField  `json:"urlencoded"`
}

// Cookie is the script-visible cookie DTO.
type Cookie struct {
	Name     string `json:"name"`
	Value    string `json:"value"`
	Path     string `json:"path,omitempty"`
	Domain   string `json:"domain,omitempty"`
	Expires  string `json:"expires,omitempty"`
	MaxAge   int    `json:"maxAge,omitempty"`
	Secure   bool   `json:"secure,omitempty"`
	HttpOnly bool   `json:"httpOnly,omitempty"`
}

// Response is the script-visible response DTO.
type Response struct {
	StatusCode int                 `json:"statusCode"`
	Status     string              `json:"status"`
	Headers    map[string][]string `json:"headers"`
	Cookies    []Cookie            `json:"cookies"`
	Body       string              `json:"body"`
	Duration   string              `json:"duration"`
}

// Input is sent to the script runner.
type Input struct {
	Phase    Phase             `json:"phase"`
	Env      map[string]string `json:"env"`
	Request  Request           `json:"request"`
	Response *Response         `json:"response,omitempty"`
}

// Result is returned by the script runner.
type Result struct {
	Env      map[string]string `json:"env"`
	Request  *Request          `json:"request,omitempty"`
	Response *Response         `json:"response,omitempty"`
	Logs     []string          `json:"logs"`
}
