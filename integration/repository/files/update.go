package files

import (
	entitiesmodel "new-born-baby-backend/integration/entities_model"
)

func (repo *FilesRepository) Update(uid string, data map[string]interface{}) error {
	if err := repo.DB.Model(&entitiesmodel.Files{}).Where("uid = ?", uid).Updates(&data).Error; err != nil {
		return err
	}
	return nil
}

func (repo *FilesRepository) UpdateStatusByUids(fileUids []string, data map[string]interface{}) error {
	err := repo.DB.Model(&entitiesmodel.Files{}).
		Where("uid IN (?)", fileUids).
		Updates(data).Error

	return err
}
