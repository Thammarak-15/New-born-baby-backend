package patient

import "gorm.io/gorm"

type MomRepository struct {
	DB *gorm.DB
}

func New(db *gorm.DB) *MomRepository {
	return &MomRepository{DB: db}
}
