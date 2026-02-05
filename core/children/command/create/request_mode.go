package create

type RequestModel struct {
	CasesUid  string `json:"cases_uid"`
	MomUid    string `json:"mom_uid"`
	Firstname string `json:"firstname"`
	Lastname  string `json:"lastname"`
	Hn        string `json:"hn"`
	DOTStr    string `json:"dot_str"`
	Weight    string `json:"weight"`
	Height    string `json:"height"`
	Sex       string `json:"sex"`
}
