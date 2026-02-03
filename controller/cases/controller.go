package cases

import (
	// Import service factory ของ cases
	casesService "new-born-baby-backend/core/cases"
)

// CasesController คือก้อนที่รวบรวม Service ทั้งหมดของ Case ไว้
type CasesController struct {
	CasesService *casesService.CasesService
}

// NewCasesController เป็นตัวสร้าง Controller เพื่อเอาไปใช้ใน Router
func NewCasesController(
	casesService *casesService.CasesService) *CasesController {
	return &CasesController{
		CasesService: casesService,
	}
}
