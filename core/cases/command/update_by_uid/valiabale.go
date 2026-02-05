package update

import (
	"fmt"
	countStatus "new-born-baby-backend/const/status"
	"strings"
	"time"
)

func Validate(request RequestModel) (map[string]interface{}, error) {
	now := time.Now()
	setData := map[string]interface{}{}

	if request.Remark != "" {
		setData["remark"] = request.Remark
	}

	if request.Status != "" {
		status, statusDesc := countStatus.GetStatusDesc(request.Status)
		if status == "" {
			return nil, fmt.Errorf("status is invalid")
		}

		setData["status"] = status
		setData["status_desc"] = statusDesc

		if status == countStatus.Approve {
			setData["approve_at"] = now
			setData["approve_at_str"] = now.Format("2006-01-02 15:04")
			setData["approve_by"] = request.ApproveBy
		}
	}

	expireMap := map[string]func() time.Time{
		"3m": func() time.Time { return now.AddDate(0, 3, 0) },
		"6m": func() time.Time { return now.AddDate(0, 6, 0) },
		"9m": func() time.Time { return now.AddDate(0, 9, 0) },
		"1y": func() time.Time { return now.AddDate(1, 0, 0) },
	}

	// เอาไว้ล่างสุดเพื่อที่จะตัดจบที่ no_expire ได้
	if request.ExpireDateType != "" {
		expireDateType := strings.ToLower(request.ExpireDateType)

		if expireDateType == "no_expire" {
			setData["expire_date_type"] = expireDateType
			setData["expire_date"] = nil
			setData["expire_date_str"] = ""
			return setData, nil
		}

		getExpire, ok := expireMap[expireDateType]

		if !ok {
			return nil, fmt.Errorf("expire_date_type is invalid")
		}

		expireAt := getExpire()
		expireAt = time.Date(expireAt.Year(), expireAt.Month(), expireAt.Day(), 0, 0, 0, 0, expireAt.Location())
		setData["expire_date_type"] = expireDateType
		setData["expire_date"] = expireAt
		setData["expire_date_str"] = expireAt.Format("2006-01-02 15:04")
	}

	return setData, nil
}
