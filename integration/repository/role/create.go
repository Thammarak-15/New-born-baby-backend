package role

import (
	models "new-born-baby-backend/integration/entities_model"
)

func (repo *RoleRepository) Create(model models.Role) (models.Role, error) {
	if err := repo.DB.Create(&model).Error; err != nil {
		return models.Role{}, err
	}
	return model, nil
}

func (repo *RoleRepository) FirstOrCreate(model *models.Role) error {
	if err := repo.DB.Model(&models.Role{}).FirstOrCreate(&model, "name = ?", model.Name).Error; err != nil {
		return err
	}
	return nil
}
