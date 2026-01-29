package patient

import (
	entitiesmodel "new-born-baby-backend/integration/entities_model"
)

func (repo *PatientRepository) GetByNationalId(nationalId string) (*entitiesmodel.Patient, error) {
	result := &entitiesmodel.Patient{}

	if err := repo.DB.Model(&entitiesmodel.Patient{}).Where("national_id = ?", nationalId).First(result).Error; err != nil {
		return nil, err
	}

	return result, nil
}

func (repo *PatientRepository) GetCheckNationalIdDuplicate(uid, nationalId string) (*entitiesmodel.Patient, error) {
	result := &entitiesmodel.Patient{}

	if err := repo.DB.Model(&entitiesmodel.Patient{}).Where("uid != ? AND national_id = ?", uid, nationalId).First(result).Error; err != nil {
		return nil, err
	}

	return result, nil
}
