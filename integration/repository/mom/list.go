package mom

import (
	models "new-born-baby-backend/integration/entities_model"
	"strings"
)

func (repo *MomRepository) List(filter models.Mom, search string, limit, offset int) ([]models.Mom, error) {
	var result []models.Mom = make([]models.Mom, 0)

	query := repo.DB.Model(&models.Mom{})

	if search != "" {
		searchValue := "%" + strings.ToLower(search) + "%"
		query = query.Where("first_name LIKE ? OR last_name LIKE ? OR national_id LIKE ? OR hn LIKE ?",
			searchValue, searchValue, searchValue, searchValue)
	}

	if err := query.Order("created_at DESC").Offset(offset).Limit(limit).Find(&result).Error; err != nil {
		return nil, err
	}

	return result, nil
}

func (repo *MomRepository) CountList(filter models.Mom, search string) (int, error) {
	var count int64
	query := repo.DB.Model(&models.Mom{})

	if search != "" {
		searchValue := "%" + strings.ToLower(search) + "%"
		query = query.Where("first_name LIKE ? OR last_name LIKE ? OR national_id LIKE ? OR hn LIKE ?",
			searchValue, searchValue, searchValue, searchValue)
	}

	if err := query.Count(&count).Error; err != nil {
		return int(count), err
	}
	return int(count), nil
}

func (repo *MomRepository) ListUnlimit(uids []string) ([]models.Mom, error) {
	var result []models.Mom = make([]models.Mom, 0)

	query := repo.DB.Model(&models.Mom{})
	if err := query.Where("uid IN (?)", uids).Find(&result).Error; err != nil {
		return nil, err
	}

	return result, nil
}
