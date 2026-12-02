package utils

import (
	"net/http"

	"github.com/nseve/music-catalog/internal/core/domain"
)

const (
	limitQueryParamKey  = "limit"
	offsetQueryParamKey = "offset"
)

func GetPagination(r *http.Request) (domain.Pagination, error) {
	limit, err := GetIntQueryParam(r, limitQueryParamKey)
	if err != nil {
		return domain.Pagination{}, nil
	}

	offset, err := GetIntQueryParam(r, offsetQueryParamKey)
	if err != nil {
		return domain.Pagination{}, nil
	}

	return domain.NewPagination(limit, offset), nil
}
