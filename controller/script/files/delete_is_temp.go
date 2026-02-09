package aed

import (
	deleteFileOnebox "new-born-baby-backend/application/onebox/delete_file"
	configDb "new-born-baby-backend/config/db"
	configEnv "new-born-baby-backend/config/env"
	ctx "new-born-baby-backend/framework/fiber"
	responseApi "new-born-baby-backend/helpers/models/response_api"
	models "new-born-baby-backend/integration/entities_model"
)

func DeleteFileTemp(c ctx.Context) (responseApi.Result, error) {
	db := configDb.DBConn
	getMember := models.Member{}
	db.Model(models.Member{}).Where("username = ?", configEnv.GetCfg().OneId.Username).First(&getMember)
	var data []models.Files
	db.Model(models.Files{}).Where("is_temp = true AND deleted_at IS NULL").Order("created_at asc").Find(&data)
	if len(data) > 0 {
		for _, x := range data {
			db.Model(models.Files{}).Delete(&models.Files{}, "uid = ?", x.Uid)

			req := deleteFileOnebox.RequestModel{
				BizId:    configEnv.GetCfg().BizId,
				OneId:    getMember.OneId,
				DataId:   x.FileId,
				DataType: "file",
			}
			deleteFileOnebox.Request(req, deleteFileOnebox.Service{
				Url:   configEnv.GetCfg().Onebox.Url,
				Token: configEnv.GetCfg().Onebox.Key,
			})

		}
	}

	result := responseApi.Result{}
	result.SetOK(nil)
	return result, nil
}
