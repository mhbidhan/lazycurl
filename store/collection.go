package store

import (
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Collection owns the root nodes of one tree.
type Collection struct {
	gorm.Model
	Name string `gorm:"not null"`

	Nodes []Node `gorm:"foreignKey:CollectionID"`

	ActiveEnvironmentID *uint         `gorm:"index"`
	ActiveEnvironment   *Environment  `gorm:"foreignKey:ActiveEnvironmentID"`
	Environments        []Environment `gorm:"foreignKey:CollectionID"`
}

// NewCollection builds a collection ready to save.
func NewCollection(name string) *Collection {
	return &Collection{
		Name: name,
	}
}

// TableName names the table GORM maps collections to.
func (*Collection) TableName() string {
	return "collections"
}

// GetCollections returns every collection that has not been soft-deleted.
func GetCollections(db *gorm.DB) ([]Collection, error) {
	var colls []Collection
	err := db.Table("collections").
		Preload("ActiveEnvironment").
		Preload("Environments").
		Find(&colls).Error
	return colls, err
}

// SaveCollection inserts or updates a collection, assigning an ID on insert.
func SaveCollection(db *gorm.DB, coll *Collection) error {
	return db.Table(coll.TableName()).Omit(clause.Associations).Save(coll).Error
}

// DeleteCollection soft deletes by primary key, so rows stay recoverable and
// GetCollections stops returning them. Environments are removed in the same
// transaction.
func DeleteCollection(db *gorm.DB, id uint) error {
	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("collection_id = ?", id).Delete(&Environment{}).Error; err != nil {
			return err
		}
		return tx.Delete(&Collection{}, id).Error
	})
}
