package files

import (
	models "new-born-baby-backend/integration/entities_model"
)

func (repo *FilesRepository) UpdatByUid(uid string, data map[string]interface{}) error {
	if err := repo.DB.Model(&models.Files{}).Where("uid = ?", uid).Updates(&data).Error; err != nil {
		return err
	}
	return nil
}

func (repo *FilesRepository) UpdateByUids(uids []string, data map[string]interface{}) error {
	if err := repo.DB.Model(&models.Files{}).Where("uid IN (?)", uids).Updates(&data).Error; err != nil {
		return err
	}
	return nil
}
