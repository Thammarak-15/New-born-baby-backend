package verify_otp

import "gorm.io/gorm"

type VerifyOTPRepository struct {
	DB *gorm.DB
}

func New(db *gorm.DB) *VerifyOTPRepository {
	return &VerifyOTPRepository{DB: db}
}
