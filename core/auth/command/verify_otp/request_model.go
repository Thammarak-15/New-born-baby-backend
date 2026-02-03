package verify_otp

type RequestModel struct {
	TypeOTP string `json:"type_otp"`
	OTP     string `json:"otp"`
	RefCode string `json:"ref_code"`
}
