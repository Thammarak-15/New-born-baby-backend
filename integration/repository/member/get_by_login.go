package member

import (
	models "new-born-baby-backend/integration/entities_model"
)

func (repo *MemberRepository) GetByLogin(username string) (*models.Member, error) {
	result := &models.Member{}

	query := repo.DB.Model(&models.Member{})

	if err := query.Where("username = ? OR email = ?", username, username).First(&result).Error; err != nil {
		return nil, err
	}

	return result, nil
}
