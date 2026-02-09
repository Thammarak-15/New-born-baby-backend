package list

import (
	ctx "new-born-baby-backend/framework/fiber"
	responseApi "new-born-baby-backend/helpers/models/response_api"
	helperPagination "new-born-baby-backend/helpers/pagination"
	models "new-born-baby-backend/integration/entities_model"
)

func (service *ListService) Handler(c ctx.Context, request RequestModel, limit, page string) (responseApi.Result, error) {
	result := responseApi.Result{}
	setFilter := models.Children{}

	convertPagination := helperPagination.ConvertPagination(limit, page)

	getList, _ := service.ChildrenRepository.List(setFilter, request.Search, convertPagination.IntLimit, convertPagination.IntPage)

	resultData := make([]ResultModel, 0)
	if len(getList) > 0 {
		for _, row := range getList {
			setData := ResultModel{
				Uid:       row.Uid.String(),
				CasesUid:  row.CasesUid.String(),
				MomUid:    row.MomUid.String(),
				Firstname: row.Firstname,
				Lastname:  row.Lastname,
				Hn:        row.Hn,
				DOTStr:    row.DOTStr,
				Weight:    row.Weight,
				Height:    row.Height,
				Sex:       row.Sex,
			}
			resultData = append(resultData, setData)
		}
	}

	count, _ := service.ChildrenRepository.CountList(setFilter, request.Search)

	resultPagination := responseApi.Pagination{
		TotalCount: count,
		TotalData:  len(resultData),
	}

	result.SetOKGetAll(resultData, resultPagination)
	return result, nil
}
