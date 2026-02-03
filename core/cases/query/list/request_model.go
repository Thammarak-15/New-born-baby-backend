package list

type RequestModel struct {
	Search string `query:"search"` // รับค่าค้นหาจาก URL
}
