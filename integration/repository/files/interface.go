package files

import "gorm.io/gorm"

type FilesReposiory struct {
	DB *gorm.DB
}

func New(db *gorm.DB) *FilesReposiory {
	return &FilesReposiory{DB: db}
}
