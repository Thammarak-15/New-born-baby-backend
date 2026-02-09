package files

import (
	models "new-born-baby-backend/integration/entities_model"
)

func (repo *FilesRepository) Create(model *models.Files) (*models.Files, error) {
	if err := repo.DB.Model(&models.Files{}).Create(&model).Error; err != nil {
		return nil, err
	}
	return model, nil
}
