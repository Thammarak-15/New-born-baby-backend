package files

import (
	entitiesmodel "new-born-baby-backend/integration/entities_model"
)

func (repo *FilesRepository) GetByUid(uid string) (*entitiesmodel.Files, error) {
	var model entitiesmodel.Files
	if err := repo.DB.Model(&entitiesmodel.Files{}).Where("uid = ?", uid).First(&model).Error; err != nil {
		return nil, err
	}
	return &model, nil
}
