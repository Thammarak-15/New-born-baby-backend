package update

type RequestModel struct {
	Status         string `json:"status"`
	ExpireDateType string `json:"expire_date_type"` // 3m 6m 1y no_expire
	ApproveBy      string `json:"approve_by"`
	Remark         string `json:"remark"`
}
