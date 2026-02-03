package list

import (
	ctx "new-born-baby-backend/framework/fiber"
	responseApi "new-born-baby-backend/helpers/models/response_api"
	helperPagination "new-born-baby-backend/helpers/pagination"
	models "new-born-baby-backend/integration/entities_model"
)

func (service *ListCaseService) Handler(c ctx.Context, request RequestModel, limit, page string) (responseApi.Result, error) {
	result := responseApi.Result{}

	setFilter := models.Cases{}

	convertPagination := helperPagination.ConvertPagination(limit, page)

	getList, err := service.CasesRepository.List(setFilter, request.Search, convertPagination.IntLimit, convertPagination.IntPage)
	if err != nil {
		return result, err
	}

	resultData := make([]ResultModel, 0)
	for _, row := range getList {
		setData := ResultModel{
			Uid:          row.Uid.String(),
			MomUid:       row.MomUid.String(),
			DOTBabyStr:   row.DOTBaby.Format("2006-01-02"), // วันเกิดเด็ก
			Status:       row.Status,
			StatusDesc:   row.StatusDesc,
			CreatedAt:    &row.CreatedAt,
			CreatedAtStr: row.CreatedAt.Format("2006-01-02 15:04"),
		}
		resultData = append(resultData, setData)
	}

	// ✅ นับจำนวนเคสทั้งหมด
	count, _ := service.CasesRepository.CountList(setFilter, request.Search)

	resultPagination := responseApi.Pagination{
		TotalCount: count,
		TotalData:  len(resultData),
	}

	result.SetOKGetAll(resultData, resultPagination)
	return result, nil
}
