package create

type RequestModel struct {
	MomUid    string     `json:"mom_uid"`
	Childrens []Children `json:"childrens"`
	FileUids  []string   `json:"file_uids"`
}

type Children struct {
	Firstname string `json:"firstname"`
	Lastname  string `json:"lastname"`
	Hn        string `json:"hn"`
	DOT       string `json:"dot"`
	DOTStr    string `json:"dot_str"`
	Weight    string `json:"weight"`
	Height    string `json:"height"`
	Sex       string `json:"sex"`
}
