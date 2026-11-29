package screen

import "github.com/mhbidhan/lazycurl/store"

// BackToExplorerMsg asks Root to restore the explorer for a collection.
type BackToExplorerMsg struct {
	Collection store.Collection
	Explorer   *ExplorerScreen
}

// EditorFinishedMsg is emitted when an external editor exits.
type EditorFinishedMsg struct {
	Field string
	Path  string
	Err   error
}

// ExecutionResponse stores an in-memory HTTP response.
type ExecutionResponse struct {
	StatusCode int
	Headers    map[string]string
	Body       string
	Duration   string
}

// RequestFinishedMsg is emitted when an async request completes.
type RequestFinishedMsg struct {
	StatusCode int
	Headers    map[string]string
	Body       string
	Duration   string
	Err        error
}
