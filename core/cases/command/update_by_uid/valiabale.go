package update

import (
	status "new-born-baby-backend/const/status"
	"time"
)

func Validate(request RequestModel) (map[string]interface{}, error) {
	setData := map[string]interface{}{}

	// --- 1. ตรวจสอบวันเกิดเด็ก (ถ้าส่งมา) ---
	if request.DOTBaby != "" {
		// เราเก็บเป็น string ไปก่อนเพื่อให้ Service ไป Parse เป็น Time ต่อ
		setData["dot_baby"] = request.DOTBaby
	}

	// --- 2. ตรวจสอบสถานะ (ถ้าส่งมา) ---
	if request.Status != "" {
		setData["status"] = request.Status
	}

	// --- 3. ตรวจสอบคำอธิบายสถานะ (ถ้าส่งมา) ---
	if request.StatusDesc != "" {
		setData["status_desc"] = request.StatusDesc
	}

	// --- 4. ตรวจสอบวันหมดอายุเคส (ถ้าส่งมา) ---
	if request.ExpireDateStr != "" {
		setData["expire_date"] = request.ExpireDateStr
	}

	// --- 5. กำหนดค่าอื่นๆ ตามสถานะ ---
	if request.Status != "" {
		setData["status"] = request.Status
		switch request.Status {
		case status.Approve:
			setData["status_desc"] = status.ApproveDesc
			now := time.Now()
			setData["approve_at"] = now
		case status.Processing:
			setData["status_desc"] = status.ProcessingDesc
		case status.Decline:
			setData["status_desc"] = status.DeclineDesc
		default:
			setData["status"] = status.Processing
			setData["status_desc"] = status.ProcessingDesc
		}
	}

	// --- 6. กำหนดวันหมดอายุเคส ตามตัวเลือก (ถ้าส่งมา) ---
	if request.ExpireDateType != "" {
		setData["expire_date_type"] = request.ExpireDateType
		now := time.Now()
		switch request.ExpireDateType {
		case "3m":
			future := now.AddDate(0, 3, 0)
			setData["expire_date"] = future
		case "6m":
			future := now.AddDate(0, 6, 0)
			setData["expire_date"] = future
		case "1y":
			future := now.AddDate(1, 0, 0)
			setData["expire_date"] = future
		case "no_expire":
			setData["expire_date"] = nil
		}

	}

	return setData, nil
}
