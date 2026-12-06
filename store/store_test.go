package store

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func testDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&Collection{}, &Request{}, &Node{}, &Environment{}); err != nil {
		t.Fatal(err)
	}
	return db
}

func TestInitDBDev(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("LAZYCURL_DEV", "1")

	db := InitDB()
	if db == nil {
		t.Fatal("InitDB returned nil")
	}
	if _, err := os.Stat(filepath.Join("tmp", "lazycurl.db")); err != nil {
		t.Fatalf("database file missing: %v", err)
	}
	if !db.Migrator().HasTable(&Collection{}) {
		t.Fatal("collections table was not migrated")
	}
	if !db.Migrator().HasTable(&Node{}) {
		t.Fatal("nodes table was not migrated")
	}
	if !db.Migrator().HasTable(&Environment{}) {
		t.Fatal("environments table was not migrated")
	}
}

func TestDBPathOverride(t *testing.T) {
	want := filepath.Join(t.TempDir(), "custom", "lazycurl.db")
	t.Setenv("LAZYCURL_DB", want)
	t.Setenv("LAZYCURL_DEV", "")

	got, err := DBPath()
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("path = %q, want %q", got, want)
	}
}

func TestDBPathDev(t *testing.T) {
	t.Setenv("LAZYCURL_DB", "")
	t.Setenv("LAZYCURL_DEV", "1")

	got, err := DBPath()
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join("tmp", "lazycurl.db")
	if got != want {
		t.Fatalf("path = %q, want %q", got, want)
	}
}

func TestDBPathUsesOSDataDir(t *testing.T) {
	t.Setenv("LAZYCURL_DB", "")
	t.Setenv("LAZYCURL_DEV", "")

	got, err := DBPath()
	if err != nil {
		t.Fatal(err)
	}

	var want string
	if runtime.GOOS == "linux" {
		if xdg := os.Getenv("XDG_DATA_HOME"); xdg != "" {
			want = filepath.Join(xdg, "lazycurl", "lazycurl.db")
		} else {
			home, err := os.UserHomeDir()
			if err != nil {
				t.Fatal(err)
			}
			want = filepath.Join(home, ".local", "share", "lazycurl", "lazycurl.db")
		}
	} else {
		dir, err := os.UserConfigDir()
		if err != nil {
			t.Fatal(err)
		}
		want = filepath.Join(dir, "lazycurl", "lazycurl.db")
	}
	if got != want {
		t.Fatalf("path = %q, want %q", got, want)
	}
}

func TestDBPathXDGDataHome(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("XDG_DATA_HOME is Linux-specific")
	}
	dataHome := t.TempDir()
	t.Setenv("XDG_DATA_HOME", dataHome)
	t.Setenv("LAZYCURL_DB", "")
	t.Setenv("LAZYCURL_DEV", "")

	got, err := DBPath()
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(dataHome, "lazycurl", "lazycurl.db")
	if got != want {
		t.Fatalf("path = %q, want %q", got, want)
	}
}

func TestInitDBOverride(t *testing.T) {
	path := filepath.Join(t.TempDir(), "custom", "lazycurl.db")
	t.Setenv("LAZYCURL_DB", path)

	db := InitDB()
	if db == nil {
		t.Fatal("InitDB returned nil")
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("database file missing: %v", err)
	}
}

func TestCollectionCRUD(t *testing.T) {
	db := testDB(t)

	created := NewCollection("work")
	if created.Name != "work" {
		t.Fatalf("name = %q", created.Name)
	}
	if created.TableName() != "collections" {
		t.Fatalf("table = %q", created.TableName())
	}

	if err := SaveCollection(db, created); err != nil {
		t.Fatal(err)
	}
	if created.ID == 0 {
		t.Fatal("save did not assign an ID")
	}

	rows, err := GetCollections(db)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].Name != "work" {
		t.Fatalf("rows = %+v", rows)
	}

	rows[0].Name = "home"
	if err := SaveCollection(db, &rows[0]); err != nil {
		t.Fatal(err)
	}
	rows, err = GetCollections(db)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].Name != "home" {
		t.Fatalf("rows after update = %+v", rows)
	}

	if err := DeleteCollection(db, created.ID); err != nil {
		t.Fatal(err)
	}
	rows, err = GetCollections(db)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 0 {
		t.Fatalf("deleted collection still listed: %+v", rows)
	}

	var kept int64
	if err := db.Unscoped().Model(&Collection{}).Where("id = ?", created.ID).Count(&kept).Error; err != nil {
		t.Fatal(err)
	}
	if kept != 1 {
		t.Fatalf("soft-deleted row count = %d, want 1", kept)
	}
}

func TestCollectionErrors(t *testing.T) {
	db := testDB(t)
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	if err := sqlDB.Close(); err != nil {
		t.Fatal(err)
	}

	if _, err := GetCollections(db); err == nil {
		t.Error("GetCollections should report a closed database")
	}
	if err := SaveCollection(db, NewCollection("work")); err == nil {
		t.Error("SaveCollection should report a closed database")
	}
	if err := DeleteCollection(db, 1); err == nil {
		t.Error("DeleteCollection should report a closed database")
	}
}
