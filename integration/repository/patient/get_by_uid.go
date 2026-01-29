package patient

import (
	models "new-born-baby-backend/integration/entities_model"
)

func (repo *PatientRepository) GetByUid(uid string) (*models.Patient, error) {
	var model models.Patient
	if err := repo.DB.Model(&models.Patient{}).Where("uid = ?", uid).First(&model).Error; err != nil {
		return nil, err
	}
	return &model, nil
}
