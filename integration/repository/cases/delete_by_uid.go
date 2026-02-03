package cases

import (
	models "new-born-baby-backend/integration/entities_model"
)

func (repo *CasesRepository) DeleteByUid(uid string) error {
	query := repo.DB.Model(&models.Cases{})

	if err := query.Where("uid = ?", uid).Delete(&models.Cases{}).Error; err != nil {
		return err
	}

	return nil
}
