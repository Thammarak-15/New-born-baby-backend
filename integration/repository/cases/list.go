package cases

import (
	entitiesmodel "new-born-baby-backend/integration/entities_model"
	"strings"
)

// List ใช้สำหรับดึงรายการเคส พร้อมระบบค้นหาและแบ่งหน้า (Pagination)
func (repo *CasesRepository) List(filter entitiesmodel.Cases, search string, limit, offset int) ([]entitiesmodel.Cases, error) {
	var result []entitiesmodel.Cases = make([]entitiesmodel.Cases, 0)

	query := repo.DB.Model(&entitiesmodel.Cases{})

	// ✅ ปรับเงื่อนไขการ Search ให้ตรงกับฟิลด์ในตาราง Cases
	if search != "" {
		searchValue := "%" + strings.ToLower(search) + "%"
		// ค้นหาจาก Status หรือ คำอธิบายสถานะ
		query = query.Where("status LIKE ? OR status_desc LIKE ?", searchValue, searchValue)
	}

	// เรียงจากใหม่ไปเก่า และทำ Pagination
	if err := query.Order("created_at DESC").Offset(offset).Limit(limit).Find(&result).Error; err != nil {
		return nil, err
	}

	return result, nil
}

// CountList ใช้สำหรับนับจำนวนเคสทั้งหมดตามเงื่อนไข เพื่อทำ Pagination
func (repo *CasesRepository) CountList(filter entitiesmodel.Cases, search string) (int, error) {
	var count int64
	query := repo.DB.Model(&entitiesmodel.Cases{})

	if search != "" {
		searchValue := "%" + strings.ToLower(search) + "%"
		query = query.Where("status LIKE ? OR status_desc LIKE ?", searchValue, searchValue)
	}

	err := query.Count(&count).Error
	return int(count), err
}
