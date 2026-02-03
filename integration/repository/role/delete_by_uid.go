package role

import (
	models "new-born-baby-backend/integration/entities_model"
)

func (repo *RoleRepository) DeleteByUid(uid string) error {
	update := repo.DB.Model(&models.Role{})

	if err := update.Where("uid = ?", uid).Delete(&models.Role{}).Error; err != nil {
		return err
	}

	return nil
}
