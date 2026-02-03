package children

import (
	models "new-born-baby-backend/integration/entities_model"
)

func (repo *ChildrenRepository) UpdateByUid(uid string, val map[string]interface{}) error {
	update := repo.DB.Model(&models.Children{})
	if err := update.Where("uid = ?", uid).Updates(val).Error; err != nil {
		return err
	}

	return nil
}
