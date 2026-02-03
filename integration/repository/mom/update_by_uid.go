package mom

import (
	models "new-born-baby-backend/integration/entities_model"
)

func (repo *MomRepository) UpdateByUid(uid string, val map[string]interface{}) error {
	update := repo.DB.Model(&models.Mom{})
	if err := update.Where("uid = ?", uid).Updates(val).Error; err != nil {
		return err
	}

	return nil
}
