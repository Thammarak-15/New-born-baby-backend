package list

import (
	ctx "new-born-baby-backend/framework/fiber"
	responseApi "new-born-baby-backend/helpers/models/response_api"
	helperPagination "new-born-baby-backend/helpers/pagination"
	casesRepo "new-born-baby-backend/integration/repository/cases"
	"time"
)

func (service *ListCaseService) Handler(c ctx.Context, request RequestModel, limit, page string) (responseApi.Result, error) {
	result := responseApi.Result{}

	orderColumn := "cases.created_at DESC"
	if request.SortBy != "" {
		table := "cases."
		if request.SortBy == "firstname" || request.SortBy == "lastname" {
			table = "moms."
		} else if request.SortBy == "fullname" {
			table = request.SortBy
		}

		order := "DESC"
		if request.OrderBy != "" {
			order = request.OrderBy
		}

		orderColumn = table + request.SortBy + " " + order
	}

	setFilter := casesRepo.ListCasesRequest{
		Search: request.Search,
		Status: request.Status,
	}
	setOption := casesRepo.ListCasesRequestOptions{
		OrderColumn: orderColumn,
	}
	convertPagination := helperPagination.ConvertPagination(limit, page)
	getList, err := service.CasesRepository.List(setFilter, setOption, convertPagination.IntLimit, convertPagination.IntPage)
	if err != nil {
		return result, err
	}

	resultData := make([]ResultModel, 0)
	for _, row := range getList {

		isExpire := false
		if row.ExpireDateType != "" && row.ExpireDateType != "no_expire" && row.ExpireDate.Before(time.Now()) {
			isExpire = true
		}

		setData := ResultModel{
			CasesUid:     row.CasesUid,
			MomUid:       row.MomUid,
			Hn:           row.Hn,
			NationalId:   row.NationalId,
			Firstname:    row.Firstname,
			Lastname:     row.Lastname,
			MobilePhone:  row.MobilePhone,
			Email:        row.Email,
			DOTBaby:      row.DOTBaby,
			IsExpire:     isExpire,
			Status:       row.Status,
			StatusDesc:   row.StatusDesc,
			CreatedAt:    row.CreatedAt,
			CreatedAtStr: row.CreatedAt.Format("2006-01-02 15:04"),
		}
		resultData = append(resultData, setData)
	}

	count, _ := service.CasesRepository.CountList(setFilter)

	resultPagination := responseApi.Pagination{
		TotalCount: count,
		TotalData:  len(resultData),
	}

	result.SetOKGetAll(resultData, resultPagination)
	return result, nil
}
