package role

import (
	models "new-born-baby-backend/integration/entities_model"

	"gorm.io/gorm"
)

type RoleRepository struct {
	DB *gorm.DB
}

func New(db *gorm.DB) *RoleRepository {
	return &RoleRepository{DB: db}
}

type IRoleRepository interface {
	Create(model models.Role) error
	FirstOrCreate(model *models.Role) error
	GetByUid(uid string) (*models.Role, error)
	UpdateByUid(uid string, val map[string]interface{}) error
}
