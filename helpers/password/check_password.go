package helper

import (
	"fmt"
	models "new-born-baby-backend/integration/entities_model"
	"strconv"
	"time"
)

func ParseThaiDatePassword(password string) (time.Time, error) {
	if len(password) != 8 {
		return time.Time{}, fmt.Errorf("invalid password format")
	}

	day := password[0:2]
	month := password[2:4]
	yearThai := password[4:8]

	yearInt, err := strconv.Atoi(yearThai)
	if err != nil {
		return time.Time{}, err
	}

	yearEng := yearInt
	if yearInt > time.Now().Year() {
		// แปลง พศ เป็น คศ
		yearEng = yearInt - 543
	}

	dateStr := fmt.Sprintf("%d-%s-%s", yearEng, month, day)

	return time.Parse("2006-01-02", dateStr)
}

func MatchChildrenBirthday(password string, childrens []models.Children) bool {
	inputDate, err := ParseThaiDatePassword(password)
	if err != nil {
		return false
	}

	layout := "2006-01-02 15:04"

	for _, row := range childrens {
		birthTime, err := time.Parse(layout, row.DOTStr)
		if err != nil {
			continue
		}

		if birthTime.Format("2006-01-02") == inputDate.Format("2006-01-02") {
			return true
		}
	}

	return false
}
