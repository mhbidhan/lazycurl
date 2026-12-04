package store

import (
	"errors"
	"testing"

	"gorm.io/gorm"
)

func TestEnvironmentCRUD(t *testing.T) {
	db := testDB(t)
	coll := NewCollection("work")
	if err := SaveCollection(db, coll); err != nil {
		t.Fatal(err)
	}

	env := NewEnvironment("dev", coll.ID)
	env.Variables = `{"baseUrl":"http://localhost","token":"abc"}`
	if err := SaveEnvironment(db, env); err != nil {
		t.Fatal(err)
	}
	if env.ID == 0 {
		t.Fatal("expected id")
	}

	loaded, err := GetEnvironment(db, env.ID)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Name != "dev" || loaded.CollectionID != coll.ID {
		t.Fatalf("loaded=%+v", loaded)
	}
	vars, err := ParseVariables(loaded.Variables)
	if err != nil {
		t.Fatal(err)
	}
	if len(vars) != 2 || vars[0].Key != "baseUrl" || vars[0].Value != "http://localhost" || vars[1].Key != "token" {
		t.Fatalf("vars=%+v", vars)
	}

	env.Name = "prod"
	env.Variables = `{"baseUrl":"https://api.example.com"}`
	if err := SaveEnvironment(db, env); err != nil {
		t.Fatal(err)
	}
	loaded, err = GetEnvironment(db, env.ID)
	if err != nil || loaded.Name != "prod" {
		t.Fatalf("loaded=%+v err=%v", loaded, err)
	}

	envs, err := GetEnvironments(db, coll.ID)
	if err != nil || len(envs) != 1 {
		t.Fatalf("envs=%+v err=%v", envs, err)
	}

	if err := DeleteEnvironment(db, env.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := GetEnvironment(db, env.ID); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("expected not found, got %v", err)
	}
}

func TestEnvironmentNameUniqueness(t *testing.T) {
	db := testDB(t)
	c1 := NewCollection("one")
	c2 := NewCollection("two")
	if err := SaveCollection(db, c1); err != nil {
		t.Fatal(err)
	}
	if err := SaveCollection(db, c2); err != nil {
		t.Fatal(err)
	}

	env := NewEnvironment("dev", c1.ID)
	if err := SaveEnvironment(db, env); err != nil {
		t.Fatal(err)
	}
	dup := NewEnvironment("dev", c1.ID)
	if err := SaveEnvironment(db, dup); err == nil {
		t.Fatal("expected duplicate name error")
	}
	sameOther := NewEnvironment("dev", c2.ID)
	if err := SaveEnvironment(db, sameOther); err != nil {
		t.Fatalf("same name in different collection should be allowed: %v", err)
	}
}

func TestEnvironmentActiveSelection(t *testing.T) {
	db := testDB(t)
	c1 := NewCollection("one")
	c2 := NewCollection("two")
	if err := SaveCollection(db, c1); err != nil {
		t.Fatal(err)
	}
	if err := SaveCollection(db, c2); err != nil {
		t.Fatal(err)
	}
	e1 := NewEnvironment("dev", c1.ID)
	e2 := NewEnvironment("prod", c1.ID)
	other := NewEnvironment("other", c2.ID)
	for _, env := range []*Environment{e1, e2, other} {
		if err := SaveEnvironment(db, env); err != nil {
			t.Fatal(err)
		}
	}

	if err := SetActiveEnvironment(db, c1.ID, &e1.ID); err != nil {
		t.Fatal(err)
	}
	colls, err := GetCollections(db)
	if err != nil {
		t.Fatal(err)
	}
	var got *Collection
	for i := range colls {
		if colls[i].ID == c1.ID {
			got = &colls[i]
		}
	}
	if got == nil || got.ActiveEnvironmentID == nil || *got.ActiveEnvironmentID != e1.ID {
		t.Fatalf("active=%+v", got)
	}
	if got.ActiveEnvironment == nil || got.ActiveEnvironment.Name != "dev" {
		t.Fatalf("active env=%+v", got.ActiveEnvironment)
	}

	if err := SetActiveEnvironment(db, c1.ID, nil); err != nil {
		t.Fatal(err)
	}
	colls, err = GetCollections(db)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range colls {
		if c.ID == c1.ID && c.ActiveEnvironmentID != nil {
			t.Fatalf("expected cleared active, got %+v", c.ActiveEnvironmentID)
		}
	}

	if err := SetActiveEnvironment(db, c1.ID, &other.ID); err == nil {
		t.Fatal("expected cross-collection rejection")
	}
}

func TestDeleteEnvironmentClearsActive(t *testing.T) {
	db := testDB(t)
	coll := NewCollection("work")
	if err := SaveCollection(db, coll); err != nil {
		t.Fatal(err)
	}
	env := NewEnvironment("dev", coll.ID)
	if err := SaveEnvironment(db, env); err != nil {
		t.Fatal(err)
	}
	if err := SetActiveEnvironment(db, coll.ID, &env.ID); err != nil {
		t.Fatal(err)
	}
	if err := DeleteEnvironment(db, env.ID); err != nil {
		t.Fatal(err)
	}
	colls, err := GetCollections(db)
	if err != nil {
		t.Fatal(err)
	}
	if len(colls) != 1 || colls[0].ActiveEnvironmentID != nil {
		t.Fatalf("colls=%+v", colls)
	}
}

func TestDeleteCollectionRemovesEnvironments(t *testing.T) {
	db := testDB(t)
	coll := NewCollection("work")
	if err := SaveCollection(db, coll); err != nil {
		t.Fatal(err)
	}
	env := NewEnvironment("dev", coll.ID)
	if err := SaveEnvironment(db, env); err != nil {
		t.Fatal(err)
	}
	if err := DeleteCollection(db, coll.ID); err != nil {
		t.Fatal(err)
	}
	var count int64
	if err := db.Model(&Environment{}).Where("collection_id = ?", coll.ID).Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("remaining envs=%d", count)
	}
}

func TestParseVariables(t *testing.T) {
	vars, err := ParseVariables(`{"b":"2","a":"1"}`)
	if err != nil {
		t.Fatal(err)
	}
	if len(vars) != 2 || vars[0].Key != "a" || vars[1].Key != "b" {
		t.Fatalf("vars=%+v", vars)
	}
	vars, err = ParseVariables(`[{"key":"a","value":"1"},{"key":"b","value":"2"}]`)
	if err != nil || len(vars) != 2 || vars[0].Key != "a" {
		t.Fatalf("vars=%+v err=%v", vars, err)
	}
	if _, err := ParseVariables(`{"a":"1","a":"2"}`); err == nil {
		t.Fatal("expected duplicate key error")
	}
	if _, err := ParseVariables(`[{"key":"a","value":"1"},{"key":"a","value":"2"}]`); err == nil {
		t.Fatal("expected duplicate array key error")
	}
	if _, err := ParseVariables(`{"":"1"}`); err == nil {
		t.Fatal("expected empty key error")
	}
	if _, err := ParseVariables(`{"a":1}`); err == nil {
		t.Fatal("expected non-string error")
	}
	if _, err := ParseVariables(`[]`); err != nil {
		t.Fatalf("empty array should be ok: %v", err)
	}
	if got := MarshalVariables([]EnvironmentVariable{{Key: "a", Value: "1"}}); got != `{"a":"1"}` {
		t.Fatalf("marshal=%q", got)
	}
}

func TestMemoryStoreEnvironments(t *testing.T) {
	mem, err := NewMemoryStore()
	if err != nil {
		t.Fatal(err)
	}
	coll := NewCollection("tmp")
	if err := mem.SaveCollection(coll); err != nil {
		t.Fatal(err)
	}
	env := NewEnvironment("dev", coll.ID)
	env.Variables = `{"k":"v"}`
	if err := mem.SaveEnvironment(env); err != nil {
		t.Fatal(err)
	}
	got, err := mem.GetEnvironments(coll.ID)
	if err != nil || len(got) != 1 || got[0].Name != "dev" {
		t.Fatalf("got=%+v err=%v", got, err)
	}
	if err := mem.SetActiveEnvironment(coll.ID, &env.ID); err != nil {
		t.Fatal(err)
	}
	colls, err := mem.GetCollections()
	if err != nil || len(colls) != 1 || colls[0].ActiveEnvironmentID == nil {
		t.Fatalf("colls=%+v err=%v", colls, err)
	}
	if err := mem.DeleteEnvironment(env.ID); err != nil {
		t.Fatal(err)
	}
	colls, err = mem.GetCollections()
	if err != nil || colls[0].ActiveEnvironmentID != nil {
		t.Fatalf("colls=%+v err=%v", colls, err)
	}
}
