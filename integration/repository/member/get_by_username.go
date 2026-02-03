package member

import (
	models "new-born-baby-backend/integration/entities_model"
)

func (repo *MemberRepository) GetByUsername(username string) (*models.Member, error) {
	result := &models.Member{}

	if err := repo.DB.Model(&models.Member{}).Where("username = ?", username).First(&result).Error; err != nil {
		return nil, err
	}

	return result, nil
}

func (repo *MemberRepository) GetCheckMemberUsername(uid, username string) (*models.Member, error) {
	result := &models.Member{}

	if err := repo.DB.Model(&models.Member{}).Where("uid != ? AND username = ?", uid, username).First(&result).Error; err != nil {
		return nil, err
	}

	return result, nil
}
