package files

import (
	models "new-born-baby-backend/integration/entities_model"
)

func (repo *FilesRepository) GetManyByFilter(filter models.Files) ([]models.Files, error) {
	var model []models.Files

	query := repo.DB.Model(&models.Files{})

	if filter.Type != "" {
		query = query.Where("type = ?", filter.Type)
	}

	if err := query.Where("cases_uid = ?", filter.CasesUid).Find(&model).Error; err != nil {
		return nil, err
	}
	return model, nil
}

func (repo *FilesRepository) CountManyByFilter(filter models.Files) (int, error) {
	var count int64

	query := repo.DB.Model(&models.Files{})

	if filter.Type != "" {
		query = query.Where("type = ?", filter.Type)
	}

	if err := query.Where("cases_uid = ?", filter.CasesUid).Count(&count).Error; err != nil {
		return int(count), err
	}
	return int(count), nil
}
