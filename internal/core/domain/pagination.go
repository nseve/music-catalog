package domain

import (
	"fmt"

	errs "github.com/nseve/music-catalog/internal/core/errors"
)

const (
	DefaultLimit = 50
	MaxLimit     = 200
)

type Pagination struct {
	Limit  *int
	Offset *int
}

func NewPagination(limit *int, offset *int) Pagination {
	return Pagination{
		Limit:  limit,
		Offset: offset,
	}
}

func (p *Pagination) Validate() error {
	if p.Limit != nil && (*p.Limit < 1 || *p.Limit > MaxLimit) {
		return fmt.Errorf(
			"limit must be between 1 and %d: %w",
			MaxLimit,
			errs.ErrInvalidArgument,
		)
	}

	if p.Offset != nil && *p.Offset < 0 {
		return fmt.Errorf(
			"offset must be non-negative: %w",
			errs.ErrInvalidArgument,
		)
	}

	return nil
}
