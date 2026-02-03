package verify_otp

import (
	ctx "new-born-baby-backend/framework/fiber"
	models "new-born-baby-backend/integration/entities_model"
)

func (repo *VerifyOTPRepository) GetByRefCode(c ctx.Context, refCode string) (*models.VerifyOTP, error) {
	result := &models.VerifyOTP{}

	query := repo.DB.Model(&models.VerifyOTP{})

	if err := query.Where("ref_code = ? AND expired_at > now()", refCode).Order("expired_at DESC").First(&result).Error; err != nil {
		return nil, err
	}
	return result, nil
}
