package children

import (
	"fmt"
	models "new-born-baby-backend/integration/entities_model"
)

func (repo *ChildrenRepository) UpdateByUid(uid string, val map[string]interface{}) error {
	fmt.Printf("val: %v\n", val)
	update := repo.DB.Model(&models.Children{})
	if err := update.Where("uid = ?", uid).Updates(val).Error; err != nil {
		return err
	}
	return nil
}
