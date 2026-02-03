package role

import (
	models "new-born-baby-backend/integration/entities_model"
)

func (repo *RoleRepository) GetLastRoleId() (string, error) {
	result := &models.Role{}
	if err := repo.DB.Model(&models.Role{}).Order("role_id DESC").Limit(1).Find(&result).Error; err != nil {
		return "", err
	}

	return result.RoleId, nil
}
