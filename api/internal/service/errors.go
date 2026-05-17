package service

import "errors"

var (
	ErrInvalidUserID  = errors.New("invalid user id")
	ErrInvalidMovieID = errors.New("invalid movie id")
)

const cacheFetchLimit = 100

func normalizeLimit(limit int) int {
	if limit <= 0 {
		return 10
	}

	if limit > 100 {
		return 100
	}

	return limit
}
