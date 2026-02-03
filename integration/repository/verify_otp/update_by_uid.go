package verify_otp

import (
	models "new-born-baby-backend/integration/entities_model"
)

func (repo *VerifyOTPRepository) UpdateByUid(uid string, val map[string]interface{}) error {
	update := repo.DB.Model(&models.VerifyOTP{})

	if err := update.Where("uid = ?", uid).Updates(val).Error; err != nil {
		return err
	}

	return nil
}
