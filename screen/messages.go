package screen

import (
	"net/http"

	"github.com/mhbidhan/lazycurl/script"
	"github.com/mhbidhan/lazycurl/store"
)

// BackToExplorerMsg asks Root to restore the explorer for a collection.
type BackToExplorerMsg struct {
	Collection store.Collection
	Explorer   *ExplorerScreen
}

// OpenImportedCollectionMsg asks Root to open a newly imported collection.
type OpenImportedCollectionMsg struct {
	Collection store.Collection
	Summary    string
}

// OpenTempCollectionMsg asks Root to open the session temp collection.
type OpenTempCollectionMsg struct{}

// ExecutionResponse stores an in-memory HTTP response.
type ExecutionResponse struct {
	StatusCode int
	Status     string
	Headers    http.Header
	Cookies    []*http.Cookie
	Body       string
	Duration   string
}

// PreScriptFinishedMsg is emitted when a pre-request script completes.
type PreScriptFinishedMsg struct {
	RunID  int
	Result script.Result
	Err    error
}

// RequestFinishedMsg is emitted when an async request completes.
type RequestFinishedMsg struct {
	RunID         int
	StatusCode    int
	Status        string
	Headers       http.Header
	Cookies       []*http.Cookie
	Body          string
	Duration      string
	Err           error
	PostLogs      []string
	PostScriptErr error
	PostEnv       map[string]string
	PostResponse  *script.Response
}

// EditorFinishedMsg is emitted when an external editor exits.
type EditorFinishedMsg struct {
	Field string
	Path  string
	Err   error
}

// QuickRequestMsg asks Root to create and open an in-memory request.
type QuickRequestMsg struct{}
