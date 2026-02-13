package create

type RequestModel struct {
	MomUid    string     `json:"mom_uid"`
	Childrens []Children `json:"childrens"`
	FileUids  []string   `json:"file_uids"`
}

type Children struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Hn        string `json:"hn"`
	DOT       string `json:"dot"`
	DOTStr    string `json:"dot_str"`
	Weight    string `json:"weight"`
	Height    string `json:"height"`
	Sex       string `json:"sex"`
}
