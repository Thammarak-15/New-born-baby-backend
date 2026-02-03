package mom

import (
	models "new-born-baby-backend/integration/entities_model"
)

func (repo *MomRepository) GetByUid(uid string) (*models.Mom, error) {
	var model models.Mom
	if err := repo.DB.Model(&models.Mom{}).Where("uid = ?", uid).First(&model).Error; err != nil {
		return nil, err
	}
	return &model, nil
}
