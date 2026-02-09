package imageproxy

import (
	saveFileCore "new-born-baby-backend/core/image_proxy/command/save_file"
	ctx "new-born-baby-backend/framework/fiber"
	responseApi "new-born-baby-backend/helpers/models/response_api"
)

func (sv *ImageProxyController) SaveFile(c ctx.Context) (responseApi.Result, error) {
	var request saveFileCore.RequestModel
	result := responseApi.Result{}

	file, err := c.FormFile("file")
	if err != nil {
		result.SetBadRequest("Bad Request", "ไฟล์ไม่ถูกต้อง")
		return result, err
	}
	request.File = file

	return sv.ImageProxyService.SaveFile.Handler(c, request)
}
