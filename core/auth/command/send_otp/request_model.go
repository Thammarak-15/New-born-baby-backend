package send_otp

type RequestModel struct {
	MomUid   string `json:"mom_uid"`
	CasesUid string `json:"cases_uid"`
}
