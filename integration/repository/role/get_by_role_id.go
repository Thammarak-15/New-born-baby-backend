package role

import (
	models "new-born-baby-backend/integration/entities_model"
)

func (repo *RoleRepository) GetByRoleId(roleId string) (*models.Role, error) {
	result := &models.Role{}

	if err := repo.DB.Model(&models.Role{}).Where("role_id = ?", roleId).First(&result).Error; err != nil {
		return nil, err
	}

	return result, nil
}
