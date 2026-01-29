package patient

import (
	models "new-born-baby-backend/integration/entities_model"
)

func (repo *PatientRepository) Create(model *models.Patient) error {
	if err := repo.DB.Create(model).Error; err != nil {
		return err
	}
	return nil
}
