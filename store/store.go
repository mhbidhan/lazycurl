package store

import (
	"log"
	"os"
	"path/filepath"
	"runtime"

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
	SaveRequestCopy(collectionID uint, name string, req *Request) (Node, error)

	GetEnvironments(collectionID uint) ([]Environment, error)
	GetEnvironment(id uint) (*Environment, error)
	SaveEnvironment(*Environment) error
	DeleteEnvironment(id uint) error
	SetActiveEnvironment(collectionID uint, envID *uint) error

	ImportCollection(CollectionImport) (*Collection, ImportSummary, error)
}

// CollectionImport is a normalized collection payload for atomic import.
type CollectionImport struct {
	Name         string
	Nodes        []ImportNode
	Environments []ImportEnvironment
}

// ImportNode is a folder or request in import order.
type ImportNode struct {
	Name     string
	Type     NodeType
	Children []ImportNode
	Request  *Request
}

// ImportEnvironment is a named variable set for import.
type ImportEnvironment struct {
	Name      string
	Variables string // JSON object/array accepted by ParseVariables
}

// ImportSummary reports what was created.
type ImportSummary struct {
	Folders      int
	Requests     int
	Environments int
	Name         string
}

// DBPath returns the SQLite database path.
//
// LAZYCURL_DB overrides the full file path. LAZYCURL_DEV=1 keeps the legacy
// local-development path tmp/lazycurl.db in the current working directory.
// Otherwise the database is stored in the OS user data directory.
func DBPath() (string, error) {
	if p := os.Getenv("LAZYCURL_DB"); p != "" {
		return p, nil
	}
	if os.Getenv("LAZYCURL_DEV") == "1" {
		return filepath.Join("tmp", "lazycurl.db"), nil
	}

	dir, err := userDataDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "lazycurl", "lazycurl.db"), nil
}

func userDataDir() (string, error) {
	if runtime.GOOS == "linux" {
		if xdg := os.Getenv("XDG_DATA_HOME"); xdg != "" {
			return xdg, nil
		}
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(home, ".local", "share"), nil
	}
	return os.UserConfigDir()
}

// InitDB opens the SQLite database and migrates the collection schema.
func InitDB() *gorm.DB {
	path, err := DBPath()
	if err != nil {
		log.Fatal("Failed to resolve database path:", err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		log.Fatal("Failed to create data directory:", err)
	}

	db, err := gorm.Open(sqlite.Open(path), &gorm.Config{})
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
