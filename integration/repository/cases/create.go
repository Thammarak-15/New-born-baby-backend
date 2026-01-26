package cases

import entitiesmodel "new-born-baby-backend/integration/entities_model"

func (repo *CasesRepository) Create(model *entitiesmodel.Cases) (*entitiesmodel.Cases, error) {

	if err := repo.DB.Model(&entitiesmodel.Cases{}).Create(&model).Error; err != nil {
		return nil, err
	}
	return model, nil
}
