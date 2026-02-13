package create

type RequestModel struct {
	CasesUid  string `json:"cases_uid"`
	MomUid    string `json:"mom_uid"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Hn        string `json:"hn"`
	DOT       string `json:"dot"`
	Weight    string `json:"weight"`
	Height    string `json:"height"`
	Sex       string `json:"sex"`
}
