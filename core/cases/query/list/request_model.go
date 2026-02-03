package list

type RequestModel struct {
	Search  string `json:"search"`   // รับค่าค้นหาจาก URL
	SortBy  string `json:"sort_by"`  // column
	OrderBy string `json:"order_by"` // asc desc
}
