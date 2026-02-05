package status

import "strings"

const (
	Approve     = "Approve"
	ApproveDesc = "อนุมัติ"

	Processing     = "Processing"
	ProcessingDesc = "รอดำเนินการ"

	Edited     = "Edited"
	EditedDesc = "แก้ไข"

	Decline     = "Decline"
	DeclineDesc = "ไม่อนุมัติ"
)

func GetStatusDesc(status string) (string, string) {
	switch strings.ToLower(status) {
	case strings.ToLower(Approve):
		return Approve, ApproveDesc
	case strings.ToLower(Processing):
		return Processing, ProcessingDesc
	case strings.ToLower(Edited):
		return Edited, EditedDesc
	case strings.ToLower(Decline):
		return Decline, DeclineDesc
	default:
		return "", ""
	}
}
