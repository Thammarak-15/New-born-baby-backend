package member

import (
	models "new-born-baby-backend/integration/entities_model"
)

func (repo *MemberRepository) GetByUid(uid string) (*models.Member, error) {
	result := &models.Member{}

	if err := repo.DB.Model(&models.Member{}).Where("uid = ?", uid).First(&result).Error; err != nil {
		return nil, err
	}

	return result, nil
}
