package cases

import entitiesmodel "new-born-baby-backend/integration/entities_model"

func (repo *CasesRepository) GetByUid(uid string) (*entitiesmodel.Cases, error) {
	var model entitiesmodel.Cases
	if err := repo.DB.Model(&entitiesmodel.Cases{}).Where("uid = ?", uid).First(&model).Error; err != nil {
		return nil, err
	}
	return &model, nil
}
