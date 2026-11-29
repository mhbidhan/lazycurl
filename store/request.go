package store

import "gorm.io/gorm"

// Request holds HTTP-specific data for a request node. Keeping it separate from
// Node avoids duplicating request state in the tree.
type Request struct {
	gorm.Model

	Method  string
	URL     string
	Headers string // JSON-encoded map[string]string
	Query   string // JSON-encoded map[string]string
	Body    string
}

// TableName names the table GORM maps requests to.
func (*Request) TableName() string {
	return "requests"
}

// NewRequest builds a request ready to save. An empty method defaults to GET.
func NewRequest(method string) *Request {
	if method == "" {
		method = "GET"
	}
	return &Request{Method: method}
}

// SaveRequest inserts or updates a request, assigning an ID on insert.
func SaveRequest(db *gorm.DB, req *Request) error {
	return db.Save(req).Error
}

// GetRequest returns one live request by id.
func GetRequest(db *gorm.DB, id uint) (*Request, error) {
	var req Request
	err := db.First(&req, id).Error
	if err != nil {
		return nil, err
	}
	return &req, nil
}

// DeleteRequest removes a request by id.
func DeleteRequest(db *gorm.DB, id uint) error {
	return db.Delete(&Request{}, id).Error
}
