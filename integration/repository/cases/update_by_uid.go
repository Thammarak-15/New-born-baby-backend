package cases

import (
	models "new-born-baby-backend/integration/entities_model"
	"time"

	"gorm.io/gorm"
)

func (repo *CasesRepository) UpdateByUid(uid string, val map[string]interface{}) error {
	update := repo.DB.Model(&models.Cases{})

	if err := update.Where("uid = ?", uid).Updates(val).Error; err != nil {
		return err
	}

	return nil
}

// function หัวปวดไอ่สัส
func (repo *CasesRepository) UpdateBulk(uids []string, vals map[string]map[string]interface{}) error {
	update := repo.DB.Model(&models.Cases{}).Where("uid IN ?", uids)

	updateData := map[string]interface{}{}
	for column := range vals[uids[0]] {

		caseSQL := "CASE uid "
		args := []interface{}{}

		for _, uid := range uids {
			value := vals[uid][column]

			if column == "expire_date" || column == "approve_at" {

				if timeString, ok := value.(string); ok && timeString != "" {
					dateTime, err := time.Parse("2006-01-02 15:04", timeString)
					if err != nil {
						return err
					}
					value = dateTime
				}

				if value == nil {
					caseSQL += "WHEN ? THEN NULL::timestamptz "
					args = append(args, uid)
				} else {
					caseSQL += "WHEN ? THEN ?::timestamptz "
					args = append(args, uid, value)
				}

				continue
			}

			if value == nil {
				caseSQL += "WHEN ? THEN NULL "
				args = append(args, uid)
			} else {
				caseSQL += "WHEN ? THEN ? "
				args = append(args, uid, value)
			}
		}

		caseSQL += "END"
		updateData[column] = gorm.Expr(caseSQL, args...)
	}

	if err := update.Updates(updateData).Error; err != nil {
		return err
	}

	return nil
}
