package cases

import (
	models "new-born-baby-backend/integration/entities_model"
)

func (repo *CasesRepository) Create(model *models.Cases) (*models.Cases, error) {

	if err := repo.DB.Model(&models.Cases{}).Create(&model).Error; err != nil {
		return nil, err
	}
	return model, nil
}
