package children

import (
	models "new-born-baby-backend/integration/entities_model"
)

func (repo *ChildrenRepository) DeleteByUid(uid string) error {
	delete := repo.DB.Model(&models.Children{})
	if err := delete.Where("uid = ?", uid).Delete(&models.Children{}).Error; err != nil {
		return err
	}

	return nil
}
