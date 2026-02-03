package patient

import entitiesmodel "new-born-baby-backend/integration/entities_model"

func (repo *MomRepository) GetByUid(uid string) (*entitiesmodel.Mom, error) {
	var model entitiesmodel.Mom
	if err := repo.DB.Model(&entitiesmodel.Mom{}).Where("uid = ?", uid).First(&model).Error; err != nil {
		return nil, err
	}
	return &model, nil
}
