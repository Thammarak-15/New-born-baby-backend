package files

import (
	models "new-born-baby-backend/integration/entities_model"
)

func (repo *FilesReposiory) Delete(uid string) error {
	if err := repo.DB.Model(&models.Files{}).Delete(&models.Files{}, "uid = ?", uid).Error; err != nil {
		return err
	}
	return nil
}
