package member

import (
	models "new-born-baby-backend/integration/entities_model"
)

func (repo *MemberRepository) Create(model models.Member) error {
	if err := repo.DB.Create(&model).Error; err != nil {
		return err
	}
	return nil
}

func (repo *MemberRepository) FirstOrCreate(model *models.Member) (*models.Member, error) {
	if err := repo.DB.Model(&models.Member{}).FirstOrCreate(&model, "username = ?", model.Username).Error; err != nil {
		return nil, err
	}
	return model, nil
}
