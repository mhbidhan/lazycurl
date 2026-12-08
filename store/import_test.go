package store

import "testing"

func TestImportCollection_DB(t *testing.T) {
	db := testDB(t)
	in := CollectionImport{
		Name: "My Col",
		Nodes: []ImportNode{
			{Name: "Folder", Type: NodeTypeDirectory, Children: []ImportNode{
				{Name: "Req", Type: NodeTypeRequest, Request: &Request{Method: "POST", URL: "https://ex.com", Headers: `[{"key":"A","value":"B","enabled":true}]`, BodyType: "raw", BodyRawType: "json", Body: "{}"}},
			}},
		},
		Environments: []ImportEnvironment{
			{Name: "Base", Variables: `{"a":"1"}`},
			{Name: "Staging", Variables: `{"a":"2"}`},
		},
	}
	coll, summary, err := ImportCollection(db, in)
	if err != nil {
		t.Fatal(err)
	}
	if coll.ID == 0 || summary.Name != "My Col" || summary.Folders != 1 || summary.Requests != 1 || summary.Environments != 2 {
		t.Fatalf("summary/coll: %+v %+v", summary, coll)
	}
	if coll.ActiveEnvironmentID == nil || coll.ActiveEnvironment == nil || coll.ActiveEnvironment.Name != "Base" {
		t.Fatalf("active env: %#v", coll.ActiveEnvironment)
	}
	nodes, err := GetNodes(db, coll.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(nodes) != 2 {
		t.Fatalf("nodes: %#v", nodes)
	}
	// dense positions
	for _, n := range nodes {
		if n.Name == "Folder" && n.Position != 0 {
			t.Fatalf("folder pos %d", n.Position)
		}
		if n.Name == "Req" && n.Position != 0 {
			t.Fatalf("req pos %d", n.Position)
		}
	}

	// duplicate name
	coll2, summary2, err := ImportCollection(db, in)
	if err != nil {
		t.Fatal(err)
	}
	if summary2.Name != "My Col (imported)" {
		t.Fatalf("dup name: %s", summary2.Name)
	}
	_ = coll2
}

func TestImportCollection_Memory(t *testing.T) {
	ms, err := NewMemoryStore()
	if err != nil {
		t.Fatal(err)
	}
	coll, _, err := ms.ImportCollection(CollectionImport{Name: "X", Nodes: []ImportNode{{Name: "R", Type: NodeTypeRequest, Request: NewRequest("GET")}}})
	if err != nil {
		t.Fatal(err)
	}
	nodes, err := ms.GetNodes(coll.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(nodes) != 1 || nodes[0].Request == nil || nodes[0].Request.Method != "GET" {
		t.Fatalf("nodes: %#v", nodes)
	}
}
