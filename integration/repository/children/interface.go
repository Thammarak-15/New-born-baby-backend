package children

import "gorm.io/gorm"

type ChildrenRepository struct {
	DB *gorm.DB
}

func New(db *gorm.DB) *ChildrenRepository {
	return &ChildrenRepository{DB: db}
}
