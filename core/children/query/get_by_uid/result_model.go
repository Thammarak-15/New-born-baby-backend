package get_by_uid

type ResultModel struct {
	Firstname string  `json:"firstname"`
	Lastname  string  `json:"lastname"`
	Hn        string  `json:"hn"`
	DOTStr    string  `json:"dot_str"`
	Weight    float64 `json:"weight"`
	Height    float64 `json:"height"`
	Sex       string  `json:"sex"`
}
