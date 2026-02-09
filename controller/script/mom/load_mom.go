package aed

import (
	ctx "new-born-baby-backend/framework/fiber"
	responseApi "new-born-baby-backend/helpers/models/response_api"
)

func LoadMom(c ctx.Context) (responseApi.Result, error) {
	result := responseApi.Result{}
	result.SetOK(nil)
	return result, nil
}
