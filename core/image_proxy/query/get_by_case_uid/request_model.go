package getbycaseuid

type RequestModel struct {
	CaseUid  string `json:"cases_uid"`
	Password string `json:"password"`
}
