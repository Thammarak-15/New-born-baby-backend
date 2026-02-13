package cases

import (
	models "new-born-baby-backend/integration/entities_model"
	"strings"
	"time"
)

type ListCasesRequest struct {
	Search string `json:"search"`
	Status string `json:"status"`
}
type ListCasesRequestOptions struct {
	OrderColumn string `json:"order_column"`
}

type ListCasesResponse struct {
	CasesUid       string     `json:"cases_uid"`
	MomUid         string     `json:"mom_uid"`
	Hn             string     `json:"hn"`
	NationalId     string     `json:"national_id"`
	FirstName      string     `json:"first_name"`
	LastName       string     `json:"last_name"`
	FullName       string     `json:"full_name"`
	MobilePhone    string     `json:"mobile_phone"`
	Email          string     `json:"email"`
	DOTBaby        string     `json:"dot_baby"`
	ExpireDateType string     `json:"expire_date_type"`
	ExpireDate     *time.Time `json:"expire_date"`
	Status         string     `json:"status"`
	StatusDesc     string     `json:"status_desc"`
	CreatedAt      *time.Time `json:"created_at"`
}

func (repo *CasesRepository) List(filter ListCasesRequest, options ListCasesRequestOptions, limit, offset int) ([]ListCasesResponse, error) {
	var result []ListCasesResponse = make([]ListCasesResponse, 0)

	query := repo.DB.Model(&models.Cases{}).
		Joins("LEFT JOIN moms ON moms.uid = cases.mom_uid").
		Joins("LEFT JOIN childrens ON childrens.cases_uid = cases.uid").
		Select(`
			cases.uid AS cases_uid,
			moms.uid AS mom_uid,
			moms.hn AS hn,
			moms.national_id AS national_id,
			moms.first_name AS first_name,
			moms.last_name AS last_name,
			(moms.first_name || ' ' || moms.last_name) AS full_name,
			moms.mobile_phone AS mobile_phone,
			moms.email AS email,
			cases.expire_date_type AS expire_date_type,
			cases.expire_date AS expire_date,
			cases.status AS status,
			cases.status_desc AS status_desc,
			cases.created_at AS created_at,
			COALESCE(STRING_AGG(childrens.dot_str, ', ' ORDER BY childrens.dot_str), '') AS dot_baby
		`).
		Group(`
			cases.uid,
			moms.uid,
			moms.hn,
			moms.national_id,
			moms.first_name,
			moms.last_name,
			moms.mobile_phone,
			moms.email,
			cases.expire_date_type,
			cases.expire_date,
			cases.status,
			cases.status_desc,
			cases.created_at
		`)

	if filter.Status != "" && filter.Status != "all" {
		query = query.Where("LOWER(cases.status) = ?", strings.ToLower(filter.Status))
	}

	if filter.Search != "" {
		searchValue := "%" + strings.ToLower(filter.Search) + "%"
		query = query.Where(`
			LOWER(moms.first_name) LIKE ? OR 
			LOWER(moms.last_name) LIKE ? OR 
			LOWER(moms.first_name || ' ' || moms.last_name) LIKE ? OR
			moms.hn LIKE ? OR 
			moms.national_id LIKE ? OR 
			moms.mobile_phone LIKE ?`,
			searchValue,
			searchValue,
			searchValue,
			searchValue,
			searchValue,
			searchValue,
		)
	}

	if err := query.Order(options.OrderColumn).Offset(offset).Limit(limit).Find(&result).Error; err != nil {
		return nil, err
	}

	return result, nil
}

func (repo *CasesRepository) CountList(filter ListCasesRequest) (int, error) {
	var count int64

	query := repo.DB.Model(&models.Cases{}).
		Joins("LEFT JOIN moms ON moms.uid = cases.mom_uid").
		Joins("LEFT JOIN childrens ON childrens.cases_uid = cases.uid").
		Select(`
			cases.uid AS cases_uid,
			moms.uid AS mom_uid,
			moms.hn AS hn,
			moms.national_id AS national_id,
			moms.first_name AS first_name,
			moms.last_name AS last_name,
			(moms.first_name || ' ' || moms.last_name) AS full_name,
			moms.mobile_phone AS mobile_phone,
			moms.email AS email,
			cases.status AS status,
			cases.status_desc AS status_desc,
			cases.created_at AS created_at,
			COALESCE(STRING_AGG(childrens.dot_str, ', ' ORDER BY childrens.dot_str), '') AS dot_baby
		`).
		Group(`
			cases.uid,
			moms.uid,
			moms.hn,
			moms.national_id,
			moms.first_name,
			moms.last_name,
			moms.mobile_phone,
			moms.email,
			cases.expire_date_type,
			cases.expire_date,
			cases.status,
			cases.status_desc,
			cases.created_at
		`)

	if filter.Status != "" && filter.Status != "all" {
		query = query.Where("LOWER(cases.status) = ?", strings.ToLower(filter.Status))
	}

	if filter.Search != "" {
		searchValue := "%" + strings.ToLower(filter.Search) + "%"
		query = query.Where(`
			LOWER(moms.first_name) LIKE ? OR 
			LOWER(moms.last_name) LIKE ? OR 
			LOWER(moms.first_name || ' ' || moms.last_name) LIKE ? OR
			moms.hn LIKE ? OR 
			moms.national_id LIKE ? OR 
			moms.mobile_phone LIKE ?`,
			searchValue,
			searchValue,
			searchValue,
			searchValue,
			searchValue,
			searchValue,
		)
	}

	if err := query.Count(&count).Error; err != nil {
		return int(count), err
	}
	return int(count), nil
}

func (repo *CasesRepository) ListUnlimit(uids []string) ([]models.Cases, error) {
	var result []models.Cases = make([]models.Cases, 0)

	query := repo.DB.Model(&models.Cases{})
	if err := query.Where("uid IN (?)", uids).Find(&result).Error; err != nil {
		return nil, err
	}

	return result, nil
}
