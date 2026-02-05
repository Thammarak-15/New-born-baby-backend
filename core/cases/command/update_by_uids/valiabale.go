package update

import (
	countStatus "new-born-baby-backend/const/status"
	"strings"
	"time"
)

func ValidateBulk(request RequestModel) ([]string, map[string]map[string]interface{}, error) {

	now := time.Now()
	updateData := map[string]map[string]interface{}{}
	casesUids := make([]string, 0)

	status, statusDesc := countStatus.GetStatusDesc(request.Status)

	for _, row := range request.Cases {

		setUpdateData := map[string]interface{}{}

		if row.Remark != "" {
			setUpdateData["remark"] = row.Remark
		}

		if status != "" {
			setUpdateData["status"] = status
			setUpdateData["status_desc"] = statusDesc

			if status == countStatus.Approve {
				setUpdateData["approve_at"] = now
				setUpdateData["approve_at_str"] = now.Format("2006-01-02 15:04")
				setUpdateData["approve_by"] = request.ApproveBy
			}
		}

		expireMap := map[string]func() time.Time{
			"3m": func() time.Time { return now.AddDate(0, 3, 0) },
			"6m": func() time.Time { return now.AddDate(0, 6, 0) },
			"9m": func() time.Time { return now.AddDate(0, 9, 0) },
			"1y": func() time.Time { return now.AddDate(1, 0, 0) },
		}

		if row.ExpireDateType != "" {
			expireDateType := strings.ToLower(row.ExpireDateType)

			if expireDateType == "no_expire" {
				setUpdateData["expire_date_type"] = expireDateType
				setUpdateData["expire_date"] = nil
				setUpdateData["expire_date_str"] = ""
			} else {
				getExpire := expireMap[expireDateType]

				expireAt := getExpire()
				expireAt = time.Date(expireAt.Year(), expireAt.Month(), expireAt.Day(), 0, 0, 0, 0, expireAt.Location())
				setUpdateData["expire_date_type"] = strings.ToLower(row.ExpireDateType)
				setUpdateData["expire_date"] = expireAt
				setUpdateData["expire_date_str"] = expireAt.Format("2006-01-02 15:04")
			}
		}

		updateData[row.CasesUid] = setUpdateData
		casesUids = append(casesUids, row.CasesUid)
	}

	return casesUids, updateData, nil
}
