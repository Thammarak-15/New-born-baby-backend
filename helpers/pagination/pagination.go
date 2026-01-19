package pagination

import "strconv"

type PaginationModel struct {
	IntPage  int `json:"int_page"`
	IntLimit int `json:"int_limit"`
}

func ConvertPagination(limit, page string) PaginationModel {

	var err error
	var intPage int
	var intLimit int

	if page != "" {
		if intPage, err = strconv.Atoi(page); err != nil {
			intPage = 1
		}
	} else {
		intPage = 1
	}

	if limit != "" {
		if intLimit, err = strconv.Atoi(limit); err != nil {
			intLimit = 10
		}
	} else {
		intLimit = 10
	}

	skip := (intPage - 1) * intLimit
	if skip < 0 {
		skip = 0
	}

	setResultDate := PaginationModel{
		IntLimit: intLimit,
		IntPage:  skip,
	}

	return setResultDate
}
