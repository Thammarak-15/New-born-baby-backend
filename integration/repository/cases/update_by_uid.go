package cases

import (
	entitiesmodel "new-born-baby-backend/integration/entities_model"
)

func (repo *CasesRepository) Update(model *entitiesmodel.Cases) error {

	if err := repo.DB.Save(model).Error; err != nil {
		return err
	}
	return nil
}
