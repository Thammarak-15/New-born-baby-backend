package patient

import (
	models "new-born-baby-backend/integration/entities_model"
)

func (repo *PatientRepository) DeleteByUid(uid string) error {
	delete := repo.DB.Model(&models.Patient{})
	if err := delete.Where("uid = ?", uid).Delete(&models.Patient{}).Error; err != nil {
		return err
	}

	return nil
}
