package store

import "gorm.io/gorm"

// DBStore wraps a gorm database and implements Store using the existing SQL
// functions. The package-level SQL functions remain available for tests and
// legacy callers; screens and chromes should use Store.
type DBStore struct {
	DB *gorm.DB
}

// NewDBStore wraps an already-open database.
func NewDBStore(db *gorm.DB) *DBStore {
	return &DBStore{DB: db}
}

func (s *DBStore) GetCollections() ([]Collection, error) { return GetCollections(s.DB) }

func (s *DBStore) SaveCollection(c *Collection) error { return SaveCollection(s.DB, c) }

func (s *DBStore) DeleteCollection(id uint) error { return DeleteCollection(s.DB, id) }

func (s *DBStore) GetNode(id uint) (Node, error) { return GetNode(s.DB, id) }

func (s *DBStore) GetNodes(collectionID uint) ([]Node, error) { return GetNodes(s.DB, collectionID) }

func (s *DBStore) CreateNode(collectionID uint, parentID *uint, afterID uint, name string, typ NodeType) (Node, error) {
	return CreateNode(s.DB, collectionID, parentID, afterID, name, typ)
}

func (s *DBStore) RenameNode(id uint, name string) error { return RenameNode(s.DB, id, name) }

func (s *DBStore) DeleteNode(id uint) error { return DeleteNode(s.DB, id) }

func (s *DBStore) MoveNode(id uint, parentID *uint, afterID uint) error {
	return MoveNode(s.DB, id, parentID, afterID)
}

func (s *DBStore) CopyNode(id uint, parentID *uint, afterID uint) (Node, error) {
	return CopyNode(s.DB, id, parentID, afterID)
}

func (s *DBStore) ReorderNode(id uint, delta int) error { return ReorderNode(s.DB, id, delta) }

func (s *DBStore) SaveRequest(req *Request) error { return SaveRequest(s.DB, req) }

func (s *DBStore) GetRequest(id uint) (*Request, error) { return GetRequest(s.DB, id) }

func (s *DBStore) DeleteRequest(id uint) error { return DeleteRequest(s.DB, id) }

func (s *DBStore) SaveRequestCopy(collectionID uint, name string, req *Request) (Node, error) {
	return SaveRequestCopy(s.DB, collectionID, name, req)
}

var _ Store = (*DBStore)(nil)

func (s *DBStore) GetEnvironments(collectionID uint) ([]Environment, error) {
	return GetEnvironments(s.DB, collectionID)
}

func (s *DBStore) GetEnvironment(id uint) (*Environment, error) { return GetEnvironment(s.DB, id) }

func (s *DBStore) SaveEnvironment(env *Environment) error { return SaveEnvironment(s.DB, env) }

func (s *DBStore) DeleteEnvironment(id uint) error { return DeleteEnvironment(s.DB, id) }

func (s *DBStore) SetActiveEnvironment(collectionID uint, envID *uint) error {
	return SetActiveEnvironment(s.DB, collectionID, envID)
}

func (s *DBStore) ImportCollection(in CollectionImport) (*Collection, ImportSummary, error) {
	return ImportCollection(s.DB, in)
}
