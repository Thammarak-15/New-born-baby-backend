package patient

import (
	// เปลี่ยน path ให้เป็นโปรเจคปัจจุบัน
	list "new-born-baby-backend/core/patient/query/list"
	ctx "new-born-baby-backend/framework/fiber"
	responseapi "new-born-baby-backend/helpers/models/response_api"
)

// ✅ ปรับให้มีการ return (responseapi.Result, error) เพื่อให้หายแดง
func (sv *PatientController) List(c ctx.Context) (responseapi.Result, error) {
	// 1. ดึง Query Parameters จาก URL
	limit := c.Query("limit") // ถ้าไม่ส่งมา ให้ default เป็น 10
	page := c.Query("page")   // ถ้าไม่ส่งมา ให้ default เป็น 1
	search := c.Query("search")

	// 2. เตรียม Request Model
	request := list.RequestModel{
		Search: search,
	}

	// 3. ✅ เรียก Service และ return ค่าทอดต่อออกไปทันที
	// วิธีนี้จะทำให้หาย Error (no value) used as value
	return sv.PatientService.ListService.Handler(c, request, limit, page)
}
