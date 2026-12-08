package store

import (
	"errors"
	"fmt"
	"strings"

	"gorm.io/gorm"
)

// SaveRequestCopy copies a request into a collection root as a new request node.
// The operation is atomic.
func SaveRequestCopy(db *gorm.DB, collectionID uint, name string, req *Request) (Node, error) {
	if req == nil {
		return Node{}, errors.New("request cannot be nil")
	}
	name = strings.TrimSpace(name)
	if name == "" {
		name = "New request"
	}

	var out Node
	err := db.Transaction(func(tx *gorm.DB) error {
		var coll Collection
		if err := tx.First(&coll, collectionID).Error; err != nil {
			return err
		}

		nodes, err := GetNodes(tx, collectionID)
		if err != nil {
			return err
		}
		name = uniqueRootRequestName(nodes, name)

		copyReq := copyRequestForSave(req)
		NormalizeRequest(&copyReq)
		if err := tx.Create(&copyReq).Error; err != nil {
			return err
		}

		pos := nextPosition(nodes, nil)
		node := Node{
			Type:         NodeTypeRequest,
			Name:         name,
			CollectionID: collectionID,
			ParentID:     nil,
			Position:     pos,
			RequestID:    &copyReq.ID,
		}
		if err := tx.Create(&node).Error; err != nil {
			return err
		}
		node.Request = &copyReq
		out = node
		return nil
	})
	return out, err
}

func copyRequestForSave(req *Request) Request {
	copyReq := *req
	copyReq.Model = gorm.Model{}
	copyReq.Method = req.Method
	copyReq.URL = req.URL
	copyReq.Headers = req.Headers
	copyReq.Query = req.Query
	copyReq.BodyType = req.BodyType
	copyReq.BodyRawType = req.BodyRawType
	copyReq.Body = req.Body
	copyReq.BodyFormData = req.BodyFormData
	copyReq.BodyURLEncoded = req.BodyURLEncoded
	copyReq.PreRequestScript = req.PreRequestScript
	copyReq.PostRequestScript = req.PostRequestScript
	return copyReq
}

func uniqueRootRequestName(nodes []Node, base string) string {
	used := map[string]struct{}{}
	for _, n := range nodes {
		if n.ParentID == nil && n.Type == NodeTypeRequest {
			used[n.Name] = struct{}{}
		}
	}
	if _, exists := used[base]; !exists {
		return base
	}
	for i := 2; ; i++ {
		candidate := fmt.Sprintf("%s %d", base, i)
		if _, exists := used[candidate]; !exists {
			return candidate
		}
	}
}
