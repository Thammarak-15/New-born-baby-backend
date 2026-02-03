package cases

import (
	models "new-born-baby-backend/integration/entities_model"
)

func (repo *CasesRepository) GetByUid(uid string) (*models.Cases, error) {
	var model models.Cases
	if err := repo.DB.Model(&models.Cases{}).Where("uid = ?", uid).First(&model).Error; err != nil {
		return nil, err
	}
	return &model, nil
}
