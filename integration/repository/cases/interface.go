package cases

import "gorm.io/gorm"

type CasesRepository struct {
	DB *gorm.DB
}

func New(db *gorm.DB) *CasesRepository {
	return &CasesRepository{DB: db}
}
