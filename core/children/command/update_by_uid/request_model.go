package update_by_uid

type RequestModel struct {
	CasesUid  string  `json:"cases_uid"`
	MomUid    string  `json:"mom_uid"`
	Uid       string  `json:"uid"`
	Firstname string  `json:"firstname"`
	Lastname  string  `json:"lastname"`
	Hn        string  `json:"hn"`
	DOT       string  `json:"dot"`
	Weight    float64 `json:"weight"`
	Height    float64 `json:"height"`
	Sex       string  `json:"sex"`
}
