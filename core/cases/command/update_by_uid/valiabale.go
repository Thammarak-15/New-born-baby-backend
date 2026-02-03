package update

func Validate(request RequestModel) (map[string]interface{}, error) {
	setData := map[string]interface{}{}

	// --- 1. ตรวจสอบวันเกิดเด็ก (ถ้าส่งมา) ---
	if request.DOTBabyStr != "" {
		// เราเก็บเป็น string ไปก่อนเพื่อให้ Service ไป Parse เป็น Time ต่อ
		setData["dot_baby_str"] = request.DOTBabyStr
	}

	// --- 2. ตรวจสอบสถานะ (ถ้าส่งมา) ---
	if request.Status != "" {
		setData["status"] = request.Status
	}

	// --- 3. ตรวจสอบคำอธิบายสถานะ (ถ้าส่งมา) ---
	if request.StatusDesc != "" {
		setData["status_desc"] = request.StatusDesc
	}

	return setData, nil
}
