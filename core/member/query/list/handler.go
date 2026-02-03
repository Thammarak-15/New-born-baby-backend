package list

import (
	ctx "new-born-baby-backend/framework/fiber"
	responseApi "new-born-baby-backend/helpers/models/response_api"
	helperPagination "new-born-baby-backend/helpers/pagination"
	models "new-born-baby-backend/integration/entities_model"
	// "github.com/golang-jwt/jwt/v4"
)

func (service *ListService) Handler(c ctx.Context, request RequestModel, limit, page string) (responseApi.Result, error) {
	// claimJwt := c.GetJWT()
	// claims := claimJwt.Claims.(jwt.MapClaims)
	// roleId := claims["role_id"].(string)
	// _ = roleId

	result := responseApi.Result{}

	setFilter := models.Member{
		RoleId: request.RoleId,
	}

	convertPagination := helperPagination.ConvertPagination(limit, page)
	getList, _ := service.MemberRepository.List(setFilter, request.IsActive, request.Search, convertPagination.IntLimit, convertPagination.IntPage)

	resultData := make([]ResultModel, 0)
	if len(getList) > 0 {
		for _, row := range getList {
			setData := ResultModel{
				Uid:          row.Uid.String(),
				Username:     row.Username,
				Firstname:    row.Firstname,
				Lastname:     row.Lastname,
				Email:        row.Email,
				Phone:        row.Phone,
				RoleId:       row.RoleId,
				IsActive:     row.IsActive,
				IsOneId:      row.IsOneId,
				CreatedAt:    &row.CreatedAt,
				CreatedAtStr: row.CreatedAt.Format("2006-01-02 15:04"),
			}
			resultData = append(resultData, setData)
		}
	}

	count, _ := service.MemberRepository.CountList(setFilter, request.IsActive, request.Search)

	resultPagination := responseApi.Pagination{
		TotalCount: count,
		TotalData:  len(resultData),
	}
	result.SetOKGetAll(resultData, resultPagination)
	return result, nil
}
