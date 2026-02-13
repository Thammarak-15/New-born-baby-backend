package update_by_uid

func Validate(request RequestModel) (map[string]interface{}, error) {
	setData := map[string]interface{}{}

	// --- 1. ข้อมูลระบุตัวตน (Identity) ---
	if request.Hn != "" {
		setData["hn"] = request.Hn
	}

	if request.NationalId != "" {
		setData["national_id"] = request.NationalId
	}

	// --- 2. ข้อมูลส่วนตัว (Personal Info) ---
	if request.FirstName != "" {
		setData["first_name"] = request.FirstName
	}

	if request.LastName != "" {
		setData["last_name"] = request.LastName
	}

	// --- 3. ข้อมูลการติดต่อ (Contact) ---
	if request.MobilePhone != "" {
		setData["mobile_phone"] = request.MobilePhone
	}

	if request.Email != "" {
		setData["email"] = request.Email
	}

	// หมายเหตุ: CreatedAt มักจะไม่ให้แก้ไขผ่านหน้า Update
	// เพื่อความปลอดภัยของประวัติข้อมูล (Data Audit)

	return setData, nil
}
