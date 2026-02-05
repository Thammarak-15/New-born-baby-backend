package children

import (
	models "new-born-baby-backend/integration/entities_model"
)

func (repo *ChildrenRepository) DeleteByOtherUid(uid, caseUid, momUid string) error {
	delete := repo.DB.Model(&models.Children{})

	if uid != "" {
		delete = delete.Where("uid = ?", uid)
	}

	if caseUid != "" {
		delete = delete.Where("cases_uid = ?", caseUid)
	}

	if momUid != "" {
		delete = delete.Where("mom_uid = ?", momUid)
	}

	if err := delete.Delete(&models.Children{}).Error; err != nil {
		return err
	}
	return nil
}
