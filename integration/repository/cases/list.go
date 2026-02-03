package cases

import (
	models "new-born-baby-backend/integration/entities_model"
	"strings"
)

func (repo *CasesRepository) List(filter models.Cases, search string, limit, offset int) ([]models.Cases, error) {
	var result []models.Cases = make([]models.Cases, 0)

	query := repo.DB.Model(&models.Cases{})

	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}

	if search != "" {
		searchValue := "%" + strings.ToLower(search) + "%"
		query = query.Where("status LIKE ? OR status_desc LIKE ?", searchValue, searchValue)
	}

	if err := query.Order("created_at DESC").Offset(offset).Limit(limit).Find(&result).Error; err != nil {
		return nil, err
	}

	return result, nil
}

func (repo *CasesRepository) CountList(filter models.Cases, search string) (int, error) {
	var count int64
	query := repo.DB.Model(&models.Cases{})

	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}

	if search != "" {
		searchValue := "%" + strings.ToLower(search) + "%"
		query = query.Where("status LIKE ? OR status_desc LIKE ?", searchValue, searchValue)
	}

	err := query.Count(&count).Error
	return int(count), err
}
