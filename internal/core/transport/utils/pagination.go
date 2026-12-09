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
		return domain.Pagination{}, err
	}

	offset, err := GetIntQueryParam(r, offsetQueryParamKey)
	if err != nil {
		return domain.Pagination{}, err
	}

	return domain.NewPagination(limit, offset), nil
}
