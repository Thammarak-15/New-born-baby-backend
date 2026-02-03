package list

import (
	ctx "new-born-baby-backend/framework/fiber"
	responseApi "new-born-baby-backend/helpers/models/response_api"
	helperPagination "new-born-baby-backend/helpers/pagination"
	models "new-born-baby-backend/integration/entities_model"
)

func (service *ListService) Handler(c ctx.Context, request RequestModel, limit, page string) (responseApi.Result, error) {
	result := responseApi.Result{}

	setFilter := models.Role{
		RoleId: request.RoleId,
	}

	convertPagination := helperPagination.ConvertPagination(limit, page)
	getList, _ := service.RoleRepository.List(setFilter, request.Search, convertPagination.IntLimit, convertPagination.IntPage)

	resultData := make([]ResultModel, 0)
	if len(getList) > 0 {
		for _, row := range getList {
			setData := ResultModel{
				Uid:    row.Uid.String(),
				Name:   row.Name,
				RoleId: row.RoleId,
			}
			resultData = append(resultData, setData)
		}
	}

	count, _ := service.RoleRepository.CountList(setFilter, request.Search)

	resultPagination := responseApi.Pagination{
		TotalCount: count,
		TotalData:  len(resultData),
	}
	result.SetOKGetAll(resultData, resultPagination)
	return result, nil
}
