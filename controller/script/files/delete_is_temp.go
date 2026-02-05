package aed

import (
	configDb "new-born-baby-backend/config/db"
	ctx "new-born-baby-backend/framework/fiber"
	responseApi "new-born-baby-backend/helpers/models/response_api"
	models "new-born-baby-backend/integration/entities_model"
	"time"
)

func DeleteFileTemp(c ctx.Context) (responseApi.Result, error) {
	db := configDb.DBConn
	now := time.Now()

	setUpdate := map[string]interface{}{
		"deleted_at": now,
	}
	db.Model(models.Files{}).Where("is_temp = true AND deleted_at IS NULL").Updates(setUpdate)

	result := responseApi.Result{}
	result.SetOK(nil)
	return result, nil
}
