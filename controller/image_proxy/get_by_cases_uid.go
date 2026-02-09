package imageproxy

import (
	getByCasesUidCore "new-born-baby-backend/core/image_proxy/query/get_by_case_uid"
	ctx "new-born-baby-backend/framework/fiber"
	responseApi "new-born-baby-backend/helpers/models/response_api"
)

func (sv *ImageProxyController) GetByCasesUid(c ctx.Context) (responseApi.Result, error) {
	result := responseApi.Result{}
	// caseUid := c.Query("uid")
	// dot := c.Query("dot")
	// if caseUid == "" {
	// 	result.SetBadRequest("ไม่พบข้อมูลเคสนี้", "ไม่พบข้อมูลเคสนี้")
	// 	return result, nil
	// }

	request := new(getByCasesUidCore.RequestModel)
	if err := c.BodyParser(request); err != nil {
		result.SetBadRequest("Bad Request", "Bad Request")
		return result, err
	}

	// request.CaseUid = caseUid
	// request.Password = dot

	return sv.ImageProxyService.GetByCasesUid.Handler(c, *request)
}
