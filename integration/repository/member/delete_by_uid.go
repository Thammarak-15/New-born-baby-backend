package member

import (
	models "new-born-baby-backend/integration/entities_model"
)

func (repo *MemberRepository) DeleteByUid(uid string) error {
	delete := repo.DB.Model(&models.Member{})

	if err := delete.Where("uid = ?", uid).Delete(&models.Member{}).Error; err != nil {
		return err
	}

	return nil
}
