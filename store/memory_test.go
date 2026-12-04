package store

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMemoryStoreSupportsTreeAndRequestOperations(t *testing.T) {
	mem, err := NewMemoryStore()
	if err != nil {
		t.Fatal(err)
	}

	coll := NewCollection("tmp")
	if err := mem.SaveCollection(coll); err != nil {
		t.Fatal(err)
	}
	if colls, err := mem.GetCollections(); err != nil || len(colls) != 1 || colls[0].Name != "tmp" {
		t.Fatalf("collections=%+v err=%v", colls, err)
	}

	root, err := mem.CreateNode(coll.ID, nil, 0, "root", NodeTypeDirectory)
	if err != nil {
		t.Fatal(err)
	}
	first, err := mem.CreateNode(coll.ID, &root.ID, 0, "first", NodeTypeRequest)
	if err != nil {
		t.Fatal(err)
	}
	second, err := mem.CreateNode(coll.ID, &root.ID, first.ID, "second", NodeTypeRequest)
	if err != nil {
		t.Fatal(err)
	}

	if err := mem.RenameNode(second.ID, "renamed"); err != nil {
		t.Fatal(err)
	}
	if node, err := mem.GetNode(second.ID); err != nil || node.Name != "renamed" {
		t.Fatalf("node=%+v err=%v", node, err)
	}
	if err := mem.ReorderNode(second.ID, -1); err != nil {
		t.Fatal(err)
	}
	copied, err := mem.CopyNode(first.ID, &root.ID, 0)
	if err != nil {
		t.Fatal(err)
	}
	if copied.ID == first.ID {
		t.Fatal("copy reused id")
	}
	if err := mem.MoveNode(copied.ID, nil, 0); err != nil {
		t.Fatal(err)
	}

	if first.RequestID == nil {
		t.Fatal("request node has no request")
	}
	req, err := mem.GetRequest(*first.RequestID)
	if err != nil {
		t.Fatal(err)
	}
	req.Method = "PUT"
	req.BodyType = "raw"
	req.BodyRawType = "text"
	req.Body = "hello"
	if err := mem.SaveRequest(req); err != nil {
		t.Fatal(err)
	}
	loaded, err := mem.GetRequest(req.ID)
	if err != nil || loaded.Method != "PUT" || loaded.Body != "hello" {
		t.Fatalf("request=%+v err=%v", loaded, err)
	}
	if err := mem.DeleteRequest(req.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := mem.GetRequest(req.ID); err == nil {
		t.Fatal("request still exists")
	}
	if err := mem.DeleteNode(root.ID); err != nil {
		t.Fatal(err)
	}
}

func TestMemoryStoreDoesNotTouchDiskDatabase(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	mem, err := NewMemoryStore()
	if err != nil {
		t.Fatal(err)
	}
	if err := mem.SaveCollection(NewCollection("memory")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "tmp", "lazycurl.db")); !os.IsNotExist(err) {
		t.Fatalf("memory store touched disk database: %v", err)
	}
}

func TestDBStoreImplementsStore(t *testing.T) {
	var _ Store = (*DBStore)(nil)
	var _ Store = (*MemoryStore)(nil)
}
