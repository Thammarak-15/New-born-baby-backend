package mom

import (
	model "new-born-baby-backend/integration/entities_model"
)

func (repo *MomRepository) GetByNationalId(nationalId string) (*model.Mom, error) {
	result := &model.Mom{}
	if err := repo.DB.Model(&model.Mom{}).Where("national_id = ?", nationalId).First(result).Error; err != nil {
		return nil, err
	}

	return result, nil
}

func (repo *MomRepository) GetCheckNationalIdDuplicate(uid, nationalId string) (*model.Mom, error) {
	result := &model.Mom{}

	if err := repo.DB.Model(&model.Mom{}).Where("uid != ? AND national_id = ?", uid, nationalId).First(result).Error; err != nil {
		return nil, err
	}

	return result, nil
}
