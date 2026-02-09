package mom

import (
	models "new-born-baby-backend/integration/entities_model"
)

func (repo *MomRepository) GetByNationalId(nationalId string) (*models.Mom, error) {
	result := &models.Mom{}
	if err := repo.DB.Model(&models.Mom{}).Where("national_id = ?", nationalId).First(result).Error; err != nil {
		return nil, err
	}

	return result, nil
}

func (repo *MomRepository) GetCheckNationalIdDuplicate(uid, nationalId string) (*models.Mom, error) {
	result := &models.Mom{}

	if err := repo.DB.Model(&models.Mom{}).Where("uid != ? AND national_id = ?", uid, nationalId).First(result).Error; err != nil {
		return nil, err
	}

	return result, nil
}
