package domain

import "errors"

var (
	ErrCommentNotFound        = errors.New("comment not found in DB")
	ErrParrentCommentNotFound = errors.New("parrent comment not found in DB")
	ErrProfileNotFound        = errors.New("user profile not found in DB")
	ErrRatingNotFound         = errors.New("rating not found in DB")
	ErrWatchLaterNotFound     = errors.New("watch later media not found in DB")
	ErrInsufficientPermisions = errors.New("insufficient permisions to interact with comment")
)
