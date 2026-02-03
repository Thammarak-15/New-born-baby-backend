package mom

import (
	models "new-born-baby-backend/integration/entities_model"
)

func (repo *MomRepository) Create(model *models.Mom) error {
	if err := repo.DB.Create(model).Error; err != nil {
		return err
	}
	return nil
}
