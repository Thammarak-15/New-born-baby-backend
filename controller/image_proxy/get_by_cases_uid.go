package imageproxy

import (
	getByCasesUidCore "new-born-baby-backend/core/image_proxy/query/get_by_case_uid"
	ctx "new-born-baby-backend/framework/fiber"
	responseapi "new-born-baby-backend/helpers/models/response_api"
)

func (sv *ImageProxyController) GetByCasesUid(c ctx.Context) (responseapi.Result, error) {
	result := responseapi.Result{}
	caseUid := c.Query("uid")
	if caseUid == "" {
		result.SetBadRequest("ไม่พบข้อมูลเคสนี้", "ไม่พบข้อมูลเคสนี้")
		return result, nil
	}
	req := new(getByCasesUidCore.RequestModel)
	if err := c.BodyParser(req); err != nil {
		result.SetBadRequest("Bad Request", "Bad Request")
		return result, err
	}

	req.CaseUid = caseUid

	return sv.ImageProxyService.GetByCasesUid.Handler(c, req)
}
