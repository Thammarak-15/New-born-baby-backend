package list

import (
	ctx "new-born-baby-backend/framework/fiber"
	responseApi "new-born-baby-backend/helpers/models/response_api"
	helperPagination "new-born-baby-backend/helpers/pagination"
	models "new-born-baby-backend/integration/entities_model"
)

func (service *ListPatientService) Handler(c ctx.Context, request RequestModel, limit, page string) (responseApi.Result, error) {
	result := responseApi.Result{}

	setFilter := models.Patient{}

	convertPagination := helperPagination.ConvertPagination(limit, page)

	getList, err := service.PatientRepo.List(setFilter, request.Search, convertPagination.IntLimit, convertPagination.IntPage)
	if err != nil {
		return result, err
	}

	resultData := make([]ResultModel, 0)
	for _, row := range getList {
		setData := ResultModel{
			Hn:           row.Hn,
			NationalId:   row.NationalId,
			Firstname:    row.Firstname,
			Lastname:     row.Lastname,
			MobilePhone:  row.MobilePhone,
			Email:        row.Email,
			CreatedAt:    &row.CreatedAt,
			CreatedAtStr: row.CreatedAt.Format("2006-01-02 15:04"),
		}
		resultData = append(resultData, setData)
	}

	count, _ := service.PatientRepo.CountList(setFilter, request.Search)

	resultPagination := responseApi.Pagination{
		TotalCount: count,
		TotalData:  len(resultData),
	}

	result.SetOKGetAll(resultData, resultPagination)
	return result, nil
}
