package children

import (
	models "new-born-baby-backend/integration/entities_model"
	"strings"
)

func (repo *ChildrenRepository) List(filter models.Children, search string, limit, offset int) ([]models.Children, error) {
	var result []models.Children = make([]models.Children, 0)

	query := repo.DB.Model(&models.Children{})

	if filter.CasesUid != nil {
		query = query.Where("cases_uid = ?", filter.CasesUid)
	}

	if filter.MomUid != nil {
		query = query.Where("mom_uid = ?", filter.MomUid)
	}

	if search != "" {
		searchValue := "%" + strings.ToLower(search) + "%"
		query = query.Where("first_name LIKE ? OR last_name LIKE ? OR hn LIKE ?",
			searchValue, searchValue, searchValue)
	}

	if err := query.Order("created_at DESC").Offset(offset).Limit(limit).Find(&result).Error; err != nil {
		return nil, err
	}
	return result, nil
}

func (repo *ChildrenRepository) CountList(filter models.Children, search string) (int, error) {
	var count int64

	query := repo.DB.Model(&models.Children{})

	if filter.CasesUid != nil {
		query = query.Where("cases_uid = ?", filter.CasesUid)
	}

	if filter.MomUid != nil {
		query = query.Where("mom_uid = ?", filter.MomUid)
	}

	if search != "" {
		searchValue := "%" + strings.ToLower(search) + "%"
		query = query.Where("first_name LIKE ? OR last_name LIKE ? OR hn LIKE ?",
			searchValue, searchValue, searchValue)
	}

	if err := query.Count(&count).Error; err != nil {
		return int(count), err
	}
	return int(count), nil
}
