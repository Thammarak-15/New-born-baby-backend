package patient

import "gorm.io/gorm"

type PatientRepository struct {
	DB *gorm.DB
}

func New(db *gorm.DB) *PatientRepository {
	return &PatientRepository{DB: db}
}
