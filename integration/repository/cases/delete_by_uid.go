package cases

import (
	entitiesmodel "new-born-baby-backend/integration/entities_model"
)

func (repo *CasesRepository) DeleteByUid(uid string) error {
	query := repo.DB.Model(&entitiesmodel.Cases{})

	if err := query.Where("uid = ?", uid).Delete(&entitiesmodel.Cases{}).Error; err != nil {
		return err
	}

	return nil
}
