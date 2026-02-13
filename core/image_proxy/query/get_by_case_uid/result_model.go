package getbycaseuid

import "time"

type ResultModel struct {
	CasesUid     string     `json:"cases_uid"`
	MomUid       string     `json:"mom_uid"`
	FirstName    string     `json:"first_name"`
	LastName     string     `json:"last_name"`
	NationalId   string     `json:"national_id"`
	Hn           string     `json:"hn"`
	MobilePhone  string     `json:"mobile_phone"`
	Email        string     `json:"email"`
	Status       string     `json:"status"`
	StatusDesc   string     `json:"status_desc"`
	CreatedAt    *time.Time `json:"created_at"`
	CreatedAtStr string     `json:"created_at_str"`
	CreatedBy    string     `json:"created_by"`
	ApproveAt    *time.Time `json:"approve_at"`
	ApproveAtStr string     `json:"approve_at_str"`
	ApproveBy    string     `json:"approve_by"`
	Childrens    []Children `json:"childrens"`
	Images       []File     `json:"images"`
	Videos       []File     `json:"videos"`
	Counts       Count      `json:"counts"`
}

type File struct {
	Uid string `json:"uid"`
	Url string `json:"url"`
}

type Count struct {
	Image int `json:"image"`
	Video int `json:"video"`
}

type Children struct {
	Uid       string     `json:"uid"`
	FirstName string     `json:"first_name"`
	LastName  string     `json:"last_name"`
	Hn        string     `json:"hn"`
	DOT       *time.Time `json:"dot"`
	DOTStr    string     `json:"dot_str"`
	Weight    string     `json:"weight"`
	Height    string     `json:"height"`
	Sex       string     `json:"sex"`
}
