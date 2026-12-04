package store

import (
	"log"
	"os"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

// Store is the persistence boundary used by screens and chromes. Package-level
// pure helpers remain for key/value parsing; all database access goes through
// this interface.
type Store interface {
	GetCollections() ([]Collection, error)
	SaveCollection(*Collection) error
	DeleteCollection(uint) error

	GetNode(uint) (Node, error)
	GetNodes(uint) ([]Node, error)
	CreateNode(uint, *uint, uint, string, NodeType) (Node, error)
	RenameNode(uint, string) error
	DeleteNode(uint) error
	MoveNode(uint, *uint, uint) error
	CopyNode(uint, *uint, uint) (Node, error)
	ReorderNode(uint, int) error

	SaveRequest(*Request) error
	GetRequest(uint) (*Request, error)
	DeleteRequest(uint) error

	GetEnvironments(collectionID uint) ([]Environment, error)
	GetEnvironment(id uint) (*Environment, error)
	SaveEnvironment(*Environment) error
	DeleteEnvironment(id uint) error
	SetActiveEnvironment(collectionID uint, envID *uint) error
}

// InitDB opens the local SQLite database and migrates the collection schema.
// The file lives in tmp/ relative to the working directory.
func InitDB() *gorm.DB {
	if err := os.MkdirAll("tmp", 0o755); err != nil {
		log.Fatal("Failed to create data directory:", err)
	}

	db, err := gorm.Open(sqlite.Open("tmp/lazycurl.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect database:", err)
	}

	// Schema migrations. Requests migrate before nodes so request foreign keys
	// have a target table; nodes migrate after collections for the same reason.
	if err := db.AutoMigrate(&Collection{}, &Request{}, &Node{}, &Environment{}); err != nil {
		log.Fatal("Failed to migrate database:", err)
	}

	return db
}
