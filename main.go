package main

import (
	"fmt"
	"net/http"
	"os"
	"time"

	configCache "new-born-baby-backend/config/cache"
	configDb "new-born-baby-backend/config/db"
	configEnv "new-born-baby-backend/config/env"
	app "new-born-baby-backend/framework/fiber"
	router "new-born-baby-backend/routers"

	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
)

func main() {
	InitTimeZone()

	vp := viper.New()
	newViper := configEnv.NewViperContext(vp)
	newViper.InitConfig()

	if err := configEnv.GetCfg().Load(newViper); err != nil {
		logrus.Error("Load configuration error", err)
		return
	}
	if err := configDb.InitDatabase(); err != nil {
		logrus.Error("init database error", err)
	}

	if err := configCache.InitCaching(); err != nil {
		logrus.Errorf("Load cache error")
	}
	apps := app.NewFiberRouter()
	router.SetRouter(apps)

	fmt.Println("ENV", os.Getenv("ENV"))
	if err := apps.Listen(":" + configEnv.GetCfg().ServerConfig.Port); err != nil && err != http.ErrServerClosed {
		logrus.Errorf("listen: %s\n", err)
		return
	}
}

func InitTimeZone() {
	timeLocal, err := time.LoadLocation("Asia/Bangkok")
	if err != nil {
		panic(err)
	}
	time.Local = timeLocal
}
