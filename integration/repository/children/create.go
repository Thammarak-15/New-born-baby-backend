package children

import (
	models "new-born-baby-backend/integration/entities_model"
)

func (repo *ChildrenRepository) Create(model *models.Children) error {
	if err := repo.DB.Create(model).Error; err != nil {
		return err
	}
	return nil
}

func (repo *ChildrenRepository) CreateBulk(models []models.Children) error {
	if err := repo.DB.Create(&models).Error; err != nil {
		return err
	}

	return nil
}
