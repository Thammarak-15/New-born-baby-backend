package verify_otp

func Validate(request RequestModel) (map[string]interface{}, error) {
	setData := map[string]interface{}{}

	// if request.MemberUid != "" {
	// 	setData["member_uid"] = request.MemberUid
	// }

	if request.TypeOTP != "" {
		setData["type_otp"] = request.TypeOTP
	}

	// if request.OTPHash != "" {
	// 	setData["otp_hash"] = request.OTPHash
	// }

	if request.RefCode != "" {
		setData["ref_code"] = request.RefCode
	}

	// layout := "2006-01-02 15:04:05"

	// if request.ExpiredAt != "" {
	// 	expiredAt, err := time.Parse(layout, request.ExpiredAt)
	// 	if err != nil {
	// 		return nil, fmt.Errorf("expired_at Format Invalid")
	// 	}
	// 	setData["expired_at"] = expiredAt
	// }

	// if request.UsedAt != "" {
	// 	usedAtTime, err := time.Parse(layout, request.UsedAt)
	// 	if err != nil {
	// 		return nil, fmt.Errorf("used_at Format Invalid")
	// 	}
	// 	setData["used_at"] = usedAtTime
	// }

	return setData, nil
}
