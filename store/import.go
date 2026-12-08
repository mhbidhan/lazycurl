package store

import (
	"fmt"
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// ImportCollection creates a new collection with nodes and environments in one
// transaction. It never merges into an existing collection.
func ImportCollection(db *gorm.DB, in CollectionImport) (*Collection, ImportSummary, error) {
	name := strings.TrimSpace(in.Name)
	if name == "" {
		name = "Imported collection"
	}

	var out *Collection
	summary := ImportSummary{}
	err := db.Transaction(func(tx *gorm.DB) error {
		unique, err := uniqueCollectionName(tx, name)
		if err != nil {
			return err
		}
		summary.Name = unique

		coll := &Collection{Name: unique}
		if err := tx.Create(coll).Error; err != nil {
			return err
		}

		for i, n := range in.Nodes {
			if err := importNode(tx, coll.ID, nil, i, n, &summary); err != nil {
				return err
			}
		}

		var firstEnvID *uint
		for i, e := range in.Environments {
			envName := strings.TrimSpace(e.Name)
			if envName == "" {
				if i == 0 {
					envName = "Imported environment"
				} else {
					envName = fmt.Sprintf("Imported environment %d", i+1)
				}
			}
			vars, err := ParseVariables(e.Variables)
			if err != nil {
				return fmt.Errorf("environment %q: %w", envName, err)
			}
			env := &Environment{CollectionID: coll.ID, Name: envName, Variables: MarshalVariables(vars)}
			// ensure unique within imported collection; should not happen but be safe
			if err := ensureUniqueEnvName(tx, coll.ID, env); err != nil {
				return err
			}
			if err := tx.Create(env).Error; err != nil {
				return err
			}
			if i == 0 {
				id := env.ID
				firstEnvID = &id
			}
			summary.Environments++
		}
		if firstEnvID != nil {
			if err := tx.Model(&Collection{}).Where("id = ?", coll.ID).Update("active_environment_id", *firstEnvID).Error; err != nil {
				return err
			}
			coll.ActiveEnvironmentID = firstEnvID
		}

		if err := tx.Preload("ActiveEnvironment").Preload("Environments").First(coll, coll.ID).Error; err != nil {
			return err
		}
		out = coll
		return nil
	})
	if err != nil {
		return nil, ImportSummary{}, err
	}
	return out, summary, nil
}

func importNode(tx *gorm.DB, collectionID uint, parentID *uint, position int, n ImportNode, summary *ImportSummary) error {
	name := strings.TrimSpace(n.Name)
	if name == "" {
		if n.Type == NodeTypeDirectory {
			name = "Imported folder"
		} else {
			name = "Imported request"
		}
	}
	typ := n.Type
	if typ != NodeTypeDirectory && typ != NodeTypeRequest {
		typ = NodeTypeRequest
	}
	node := &Node{Type: typ, Name: name, CollectionID: collectionID, ParentID: parentID, Position: position}
	if typ == NodeTypeRequest {
		req := n.Request
		if req == nil {
			req = NewRequest("")
		}
		// copy to avoid mutating caller
		copyReq := *req
		NormalizeRequest(&copyReq)
		if err := tx.Omit(clause.Associations).Create(&copyReq).Error; err != nil {
			return err
		}
		node.RequestID = &copyReq.ID
	} else {
		summary.Folders++
	}
	if err := tx.Omit(clause.Associations).Create(node).Error; err != nil {
		return err
	}
	if typ == NodeTypeRequest {
		summary.Requests++
	}
	if typ == NodeTypeDirectory {
		for i, child := range n.Children {
			if err := importNode(tx, collectionID, &node.ID, i, child, summary); err != nil {
				return err
			}
		}
	}
	return nil
}

func uniqueCollectionName(tx *gorm.DB, base string) (string, error) {
	name := base
	for i := 0; ; i++ {
		candidate := name
		if i == 1 {
			candidate = fmt.Sprintf("%s (imported)", base)
		} else if i > 1 {
			candidate = fmt.Sprintf("%s (imported %d)", base, i)
		}
		var count int64
		if err := tx.Model(&Collection{}).Where("name = ?", candidate).Count(&count).Error; err != nil {
			return "", err
		}
		if count == 0 {
			return candidate, nil
		}
	}
}

func ensureUniqueEnvName(tx *gorm.DB, collectionID uint, env *Environment) error {
	base := env.Name
	for i := 0; ; i++ {
		candidate := base
		if i > 0 {
			candidate = fmt.Sprintf("%s (%d)", base, i+1)
		}
		var count int64
		if err := tx.Model(&Environment{}).Where("collection_id = ? AND name = ?", collectionID, candidate).Count(&count).Error; err != nil {
			return err
		}
		if count == 0 {
			env.Name = candidate
			return nil
		}
	}
}
