package create

import (
	ctx "new-born-baby-backend/framework/fiber"
	responseapi "new-born-baby-backend/helpers/models/response_api"
)

func (sv *CreatePatientService)Handler(c ctx.Context, request *RequestModel) (responseapi.Result, error) {

	result := responseapi.Result{}

	return result, nil

}
