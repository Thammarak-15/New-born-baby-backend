package cases

import (
	models "new-born-baby-backend/integration/entities_model"
)

func (repo *CasesRepository) GetByUid(uid string) (*models.Cases, error) {
	result := &models.Cases{}
	if err := repo.DB.Model(&models.Cases{}).Where("uid = ?", uid).First(&result).Error; err != nil {
		return nil, err
	}
	return result, nil
}
