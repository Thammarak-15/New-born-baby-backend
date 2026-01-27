package member

import (
	models "new-born-baby-backend/integration/entities_model"

	"gorm.io/gorm"
)

type MemberRepository struct {
	DB *gorm.DB
}

func New(db *gorm.DB) *MemberRepository {
	return &MemberRepository{DB: db}
}

type IMemberRepository interface {
	Create(model models.Member) error
	FirstOrCreate(model *models.Member) error
	GetByUid(uid string) (*models.Member, error)
	GetByLogin(username string) (*models.Member, error)
	GetByUsername(username string) (*models.Member, error)
	UpdateByUid(uid string, val map[string]interface{}) error
	DeleteByUid(uid string) error
	List(filter models.Member, search string, limit, page int) ([]models.Member, error)
	CountList(filter models.Member, search string) (int, error)
}
