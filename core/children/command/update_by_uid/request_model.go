package update_by_uid

type RequestModel struct {
	Uid       string  `json:"uid"`
	CasesUid  string  `json:"cases_uid"`
	MomUid    string  `json:"mom_uid"`
	FirstName string  `json:"first_name"`
	LastName  string  `json:"last_name"`
	Hn        string  `json:"hn"`
	DOT       string  `json:"dot"`
	Weight    float64 `json:"weight"`
	Height    float64 `json:"height"`
	Sex       string  `json:"sex"`
}
