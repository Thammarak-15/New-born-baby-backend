package imageproxy

import (
	deleteFileCore "new-born-baby-backend/core/image_proxy/command/delete_file"
	ctx "new-born-baby-backend/framework/fiber"
	responseApi "new-born-baby-backend/helpers/models/response_api"
)

func (ctrl *ImageProxyController) DeleteFile(c ctx.Context) (responseApi.Result, error) {
	var request deleteFileCore.RequestModel
	uid := c.Params("uid")
	request.Uid = uid
	return ctrl.ImageProxyService.DeleteFile.Handle(c, request)
}
