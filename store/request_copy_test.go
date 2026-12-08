package store

import "testing"

func TestSaveRequestCopy_DB(t *testing.T) {
	db := testDB(t)
	coll := NewCollection("A")
	if err := SaveCollection(db, coll); err != nil { t.Fatal(err) }
	// existing root request with same name
	n1, err := CreateNode(db, coll.ID, nil, 0, "My Req", NodeTypeRequest)
	if err != nil { t.Fatal(err) }
	_ = n1

	req := &Request{Method: "POST", URL: "https://ex.com", Headers: `[{"key":"A","value":"1","enabled":true,"type":"text"}]`, Query: `[]`, BodyType: "raw", BodyRawType: "json", Body: "{\"a\":1}", PreRequestScript: "console.log('pre')", PostRequestScript: "console.log('post')"}
	node, err := SaveRequestCopy(db, coll.ID, "My Req", req)
	if err != nil { t.Fatal(err) }
	if node.Name != "My Req 2" { t.Fatalf("name=%q", node.Name) }
	if node.ParentID != nil { t.Fatalf("expected root") }
	if node.RequestID == nil { t.Fatal("no request") }
	got, err := GetRequest(db, *node.RequestID)
	if err != nil { t.Fatal(err) }
	if got.Method != "POST" || got.URL != "https://ex.com" || got.Body != "{\"a\":1}" || got.PreRequestScript != "console.log('pre')" || got.PostRequestScript != "console.log('post')" {
		t.Fatalf("copied req: %+v", got)
	}
	if got.ID == 0 || got.ID == req.ID { t.Fatalf("id not fresh: %d", got.ID) }

	// appends at root
	n3, err := SaveRequestCopy(db, coll.ID, "Other", &Request{Method: "GET"})
	if err != nil { t.Fatal(err) }
	nodes, _ := GetNodes(db, coll.ID)
	var roots []Node
	for _, n := range nodes { if n.ParentID == nil { roots = append(roots, n) } }
	if len(roots) != 3 { t.Fatalf("roots=%d", len(roots)) }
	if roots[2].ID != n3.ID { t.Fatalf("not appended: %+v", roots) }

	// failure rolls back
	_, err = SaveRequestCopy(db, 99999, "X", &Request{Method: "GET"})
	if err == nil { t.Fatal("expected error") }
}

func TestSaveRequestCopy_Memory(t *testing.T) {
	ms, err := NewMemoryStore()
	if err != nil { t.Fatal(err) }
	coll := NewCollection("A")
	if err := ms.SaveCollection(coll); err != nil { t.Fatal(err) }
	node, err := ms.SaveRequestCopy(coll.ID, "Req", &Request{Method: "GET", URL: "https://x.com"})
	if err != nil { t.Fatal(err) }
	if node.ID == 0 || node.Name != "Req" { t.Fatalf("node=%+v", node) }
}
