package update_by_uid

type RequestModel struct {
	Uid       string  `json:"uid"`
	CasesUid  string  `json:"cases_uid"`
	MomUid    string  `json:"mom_uid"`
	Firstname string  `json:"firstname"`
	Lastname  string  `json:"lastname"`
	Hn        string  `json:"hn"`
	DOT       string  `json:"dot"`
	Weight    float64 `json:"weight"`
	Height    float64 `json:"height"`
	Sex       string  `json:"sex"`
}
