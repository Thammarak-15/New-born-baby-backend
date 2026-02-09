package children

import (
	models "new-born-baby-backend/integration/entities_model"
)

func (repo *ChildrenRepository) GetByHn(hn string) (*models.Children, error) {
	var model models.Children
	if err := repo.DB.Model(&models.Children{}).Where("hn = ?", hn).First(&model).Error; err != nil {
		return nil, err
	}
	return &model, nil
}
