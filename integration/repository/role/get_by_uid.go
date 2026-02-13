package role

import (
	models "new-born-baby-backend/integration/entities_model"
)

func (repo *RoleRepository) GetByUid(uid string) (*models.Role, error) {
	result := &models.Role{}

	if err := repo.DB.Model(&models.Role{}).Where("uid = ? OR role_id = ?", uid, uid).First(&result).Error; err != nil {
		return nil, err
	}

	return result, nil
}
