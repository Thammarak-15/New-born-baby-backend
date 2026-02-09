package files

import "gorm.io/gorm"

type FilesRepository struct {
	DB *gorm.DB
}

func New(db *gorm.DB) *FilesRepository {
	return &FilesRepository{DB: db}
}
