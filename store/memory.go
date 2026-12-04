package store

import (
	"fmt"
	"sync/atomic"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

var memoryDBID atomic.Uint64

// MemoryStore is a session-only Store backed by isolated in-memory SQLite. It
// embeds DBStore so node ordering, cascades, validation, and request behavior
// match persisted collections.
type MemoryStore struct {
	*DBStore
}

// NewMemoryStore opens a unique in-memory database, migrates it, and limits it
// to one connection so every query sees the same schema.
func NewMemoryStore() (*MemoryStore, error) {
	id := memoryDBID.Add(1)
	dsn := fmt.Sprintf("file:lazycurl-memory-%d?mode=memory&cache=shared", id)
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	if sqlDB, err := db.DB(); err == nil {
		sqlDB.SetMaxOpenConns(1)
	} else {
		return nil, err
	}
	if err := db.AutoMigrate(&Collection{}, &Request{}, &Node{}, &Environment{}); err != nil {
		return nil, err
	}
	return &MemoryStore{DBStore: NewDBStore(db)}, nil
}

var _ Store = (*MemoryStore)(nil)
