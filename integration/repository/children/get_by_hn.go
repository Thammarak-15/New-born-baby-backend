package children

import (
	models "new-born-baby-backend/integration/entities_model"
)

func (repo *ChildrenRepository) GetByHn(Hn string) (*models.Children, error) {
	var model models.Children
	if err := repo.DB.Model(&models.Children{}).Where("hn = ?", Hn).First(&model).Error; err != nil {
		return nil, err
	}
	return &model, nil
}
