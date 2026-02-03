package role

import (
	models "new-born-baby-backend/integration/entities_model"
	"strings"
)

func (repo *RoleRepository) List(filter models.Role, search string, limit, page int) ([]models.Role, error) {
	var result []models.Role = make([]models.Role, 0)

	query := repo.DB.Model(&models.Role{})

	if search != "" {
		tempSearch := "%" + strings.ToLower(search) + "%"
		query = query.Where("name LIKE ?", "%"+tempSearch+"%")
	}

	if filter.RoleId != "" {
		query = query.Where("role_id LIKE ?", filter.RoleId)
	}

	if err := query.Order("created_at DESC").Offset(page).Limit(limit).Find(&result).Error; err != nil {
		return nil, err
	}
	return result, nil
}

func (repo *RoleRepository) CountList(filter models.Role, search string) (int, error) {
	var count int64

	query := repo.DB.Model(&models.Role{})

	if search != "" {
		tempSearch := "%" + strings.ToLower(search) + "%"
		query = query.Where("name LIKE ?", "%"+tempSearch+"%")
	}

	if filter.RoleId != "" {
		query = query.Where("role_id LIKE ?", filter.RoleId)
	}

	if err := query.Count(&count).Error; err != nil {
		return int(count), err
	}

	return int(count), nil
}
