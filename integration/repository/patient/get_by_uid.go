package patient

import entitiesmodel "new-born-baby-backend/integration/entities_model"

func (repo *PatientRepository) GetByUid(uid string) (*entitiesmodel.Patient, error) {
	var model entitiesmodel.Patient
	if err := repo.DB.Model(&entitiesmodel.Patient{}).Where("uid = ?", uid).First(&model).Error; err != nil {
		return nil, err
	}
	return &model, nil
}
