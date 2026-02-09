package update

type RequestModel struct {
	Status    string  `json:"status"`
	ApproveBy string  `json:"approve_by"`
	Cases     []Cases `json:"cases"`
}

type Cases struct {
	CasesUid       string `json:"cases_uid"`
	MomUid         string `json:"mom_uid"`          // เผื่อได้ใช้
	ExpireDateType string `json:"expire_date_type"` // 3m 6m 1y no_expire
	Remark         string `json:"remark"`
}
