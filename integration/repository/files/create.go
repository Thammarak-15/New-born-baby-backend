package files

import (
	entitiesmodel "new-born-baby-backend/integration/entities_model"
)

func (repo *FilesRepository) Create(model *entitiesmodel.Files) (*entitiesmodel.Files, error) {
	if err := repo.DB.Model(&entitiesmodel.Files{}).Create(&model).Error; err != nil {
		return nil, err
	}
	return model, nil
}
