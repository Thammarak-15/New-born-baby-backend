package cases

import (
	service "new-born-baby-backend/core/image_proxy/query/get_by_case_uid"
	ctx "new-born-baby-backend/framework/fiber"
	responseApi "new-born-baby-backend/helpers/models/response_api"
)

func (sv *CasesController) GetByUid(c ctx.Context) (responseApi.Result, error) {
	uid := c.Params("uid")
	result := responseApi.Result{}

	// // V1 Core Cases
	// result, err := sv.CasesService.GetByUidService.Handler(c, uid)

	request := new(service.RequestModel)
	request.CaseUid = uid

	result, err := sv.ImageProxyService.GetByCasesUid.Handler(c, *request)
	return result, err
}
