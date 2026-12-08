package chrome

import "github.com/mhbidhan/lazycurl/store"

// OpenCollectionMsg asks the root screen to open the explorer for a collection.
// The collections popup emits it rather than switching screens itself, so only
// the root owns screen changes.
type OpenCollectionMsg struct {
	Collection store.Collection
}

// OpenRequestMsg asks the root screen to open the request workspace.
type OpenRequestMsg struct {
	Collection store.Collection
	Node       store.Node
	Request    store.Request
	Store      store.Store
	Message    string
}

// MethodSelectedMsg is emitted by the method picker when a method is chosen.
type MethodSelectedMsg struct {
	Method string
}

// CurlImportedMsg carries a parsed curl request to Root for temp creation.
type CurlImportedMsg struct{ Request store.Request }

// ActiveEnvironmentChangedMsg reports a collection environment selection change.
type ActiveEnvironmentChangedMsg struct {
	Collection  store.Collection
	Environment *store.Environment
}
