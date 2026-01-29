package patient

import (
	models "new-born-baby-backend/integration/entities_model"
	"strings"
)

func (repo *PatientRepository) List(filter models.Patient, search string, limit, offset int) ([]models.Patient, error) {
	var result []models.Patient = make([]models.Patient, 0)

	query := repo.DB.Model(&models.Patient{})

	if search != "" {
		searchValue := "%" + strings.ToLower(search) + "%"
		query = query.Where("firstname LIKE ? OR lastname LIKE ? OR national_id LIKE ? OR hn LIKE ?",
			searchValue, searchValue, searchValue, searchValue)
	}

	if err := query.Order("created_at DESC").Offset(offset).Limit(limit).Find(&result).Error; err != nil {
		return nil, err
	}

	return result, nil
}

func (repo *PatientRepository) CountList(filter models.Patient, search string) (int, error) {
	var count int64
	query := repo.DB.Model(&models.Patient{})

	if search != "" {
		searchValue := "%" + strings.ToLower(search) + "%"
		query = query.Where("firstname LIKE ? OR lastname LIKE ? OR national_id LIKE ? OR hn LIKE ?",
			searchValue, searchValue, searchValue, searchValue)
	}

	if err := query.Count(&count).Error; err != nil {
		return int(count), err
	}
	return int(count), nil
}
