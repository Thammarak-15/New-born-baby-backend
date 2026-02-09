package files

import (
	models "new-born-baby-backend/integration/entities_model"
)

func (repo *FilesRepository) GetByUid(uid string) (*models.Files, error) {
	result := &models.Files{}
	if err := repo.DB.Model(&models.Files{}).Where("uid = ?", uid).First(&result).Error; err != nil {
		return nil, err
	}
	return result, nil
}
