package update

func Validate(request RequestModel) (map[string]interface{}, error) {
	setData := map[string]interface{}{}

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
