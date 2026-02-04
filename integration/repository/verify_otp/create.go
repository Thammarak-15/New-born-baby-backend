package verify_otp

import (
	ctx "new-born-baby-backend/framework/fiber"
	models "new-born-baby-backend/integration/entities_model"
)

func (repo *VerifyOTPRepository) Create(ctx ctx.Context, model *models.VerifyOTP) (*string, error) {
	if err := repo.DB.Create(&model).Error; err != nil {
		return nil, err
	}

	uid := model.Uid.String()
	return &uid, nil
}
