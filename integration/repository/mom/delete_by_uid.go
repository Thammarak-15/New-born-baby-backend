package mom

import (
	models "new-born-baby-backend/integration/entities_model"
)

func (repo *MomRepository) DeleteByUid(uid string) error {
	delete := repo.DB.Model(&models.Mom{})
	if err := delete.Where("uid = ?", uid).Delete(&models.Mom{}).Error; err != nil {
		return err
	}

	return nil
}
