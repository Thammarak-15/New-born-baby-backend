package role

import (
	models "new-born-baby-backend/integration/entities_model"
)

func (repo *RoleRepository) GetByName(name string) (*models.Role, error) {
	result := &models.Role{}

	if err := repo.DB.Model(&models.Role{}).Where("name = ?", name).First(&result).Error; err != nil {
		return nil, err
	}

	return result, nil
}

func (repo *RoleRepository) GetCheckRoleName(uid, name string) (*models.Role, error) {
	result := &models.Role{}

	if err := repo.DB.Model(&models.Role{}).Where("uid != ? AND name = ?", uid, name).First(&result).Error; err != nil {
		return nil, err
	}

	return result, nil
}
