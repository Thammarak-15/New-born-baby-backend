package db

import (
	"fmt"
	configEnv "new-born-baby-backend/config/env"
	models "new-born-baby-backend/integration/entities_model"

	"github.com/sirupsen/logrus"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var (
	DBConn *gorm.DB
)

type Store struct {
	DB *gorm.DB
}

func NewStore(db *gorm.DB) *Store {
	return &Store{
		DB: DBConn,
	}
}

func InitDatabase() error {
	var err error

	dsn := fmt.Sprintf("host=%v user=%v password=%v dbname=%v port=%v sslmode=disable TimeZone=Asia/Bangkok",
		configEnv.GetCfg().Db.DbHost,
		configEnv.GetCfg().Db.DbUsername,
		configEnv.GetCfg().Db.DbPass,
		configEnv.GetCfg().Db.DbName,
		configEnv.GetCfg().Db.DbPort,
	)
	fmt.Println(dsn)

	DBConn, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		logrus.Error("connection db error")
		return err
	}

	DBConn.AutoMigrate(
		&models.Cases{},
		&models.Children{},
		&models.Files{},
		&models.Member{},
		&models.Mom{},
		&models.Role{},
		&models.VerifyOTP{},
	)

	return nil
}
