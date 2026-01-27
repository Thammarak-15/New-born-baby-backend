package member

import (
	models "new-born-baby-backend/integration/entities_model"
	"strings"
)

func (repo *MemberRepository) List(filter models.Member, isActive, search string, limit, page int) ([]models.Member, error) {
	var result []models.Member = make([]models.Member, 0)

	query := repo.DB.Model(&models.Member{})

	if search != "" {
		searchValue := "%" + strings.ToLower(search) + "%"
		query = query.Where("username Like ? OR firstname LIKE ? OR lastname LIKE ? OR email LIKE ? OR phone LIKE ?", searchValue, searchValue, searchValue, searchValue, searchValue)
	}

	if filter.RoleId != "" {
		query = query.Where("role_id LIKE ?", filter.RoleId)
	}

	if strings.ToLower(isActive) != "all" && isActive != "" {
		if strings.ToLower(isActive) == "y" {
			query = query.Where("is_active = true")
		}
		if strings.ToLower(isActive) == "n" {
			query = query.Where("is_active = false")
		}
	}

	if err := query.Order("created_at DESC").Offset(page).Limit(limit).Find(&result).Error; err != nil {
		return nil, err
	}
	return result, nil
}

func (repo *MemberRepository) CountList(filter models.Member, isActive, search string) (int, error) {
	var count int64

	query := repo.DB.Model(&models.Member{})

	if search != "" {
		searchValue := "%" + strings.ToLower(search) + "%"
		query = query.Where("username Like ? OR firstname LIKE ? OR lastname LIKE ? OR email LIKE ? OR phone LIKE ?", searchValue, searchValue, searchValue, searchValue, searchValue)
	}

	if filter.RoleId != "" {
		query = query.Where("role_id LIKE ?", filter.RoleId)
	}

	if strings.ToLower(isActive) != "all" && isActive != "" {
		if strings.ToLower(isActive) == "y" {
			query = query.Where("is_active = true")
		}
		if strings.ToLower(isActive) == "n" {
			query = query.Where("is_active = false")
		}
	}

	if err := query.Count(&count).Error; err != nil {
		return int(count), err
	}

	return int(count), nil
}
