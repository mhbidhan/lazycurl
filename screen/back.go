package screen

import "github.com/mhbidhan/lazycurl/store"

// BackToExplorerMsg asks Root to restore the explorer for a collection.
type BackToExplorerMsg struct {
	Collection store.Collection
	Explorer   *ExplorerScreen
}
