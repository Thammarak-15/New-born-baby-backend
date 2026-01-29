package patient

import (
	model "new-born-baby-backend/integration/entities_model"
)

func (repo *PatientRepository) GetByNationalId(nationalId string) (*model.Patient, error) {
	result := &model.Patient{}
	if err := repo.DB.Model(&model.Patient{}).Where("national_id = ?", nationalId).First(result).Error; err != nil {
		return nil, err
	}

	return result, nil
}

func (repo *PatientRepository) GetCheckNationalIdDuplicate(uid, nationalId string) (*model.Patient, error) {
	result := &model.Patient{}

	if err := repo.DB.Model(&model.Patient{}).Where("uid != ? AND national_id = ?", uid, nationalId).First(result).Error; err != nil {
		return nil, err
	}

	return result, nil
}
