package files

import (
	entitiesmodel "new-born-baby-backend/integration/entities_model"
)

func (repo *FilesReposiory) Update(uid string, data map[string]interface{}) error {
	if err := repo.DB.Model(&entitiesmodel.Files{}).Where("uid = ?", uid).Updates(&data).Error; err != nil {
		return err
	}
	return nil
}
