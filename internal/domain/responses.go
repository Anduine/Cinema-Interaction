package domain

type PaginatedCommentsResponse struct {
	Data       []*Comment `json:"data"`
	TotalItems int        `json:"totalItems"`
	TotalPages int        `json:"totalPages"`
	Page       int        `json:"page"`
}

type CreateCommentResponse struct {
	Data    *Comment `json:"data"`
	Message string   `json:"message"`
}

type MediaListResponse struct {
	Data       []*MediaItem `json:"data"`
	TotalItems int          `json:"totalItems"`
	TotalPages int          `json:"totalPages"`
	Page       int          `json:"page"`
	Limit      int          `json:"limit"`
}

type MediaListsStatusResponse struct {
	Data *MediaInLists `json:"data"`
}

type UserProfileResponse struct {
	Data *UserProfile `json:"data"`
}

type AvarageRatingResponse struct {
	Data *MediaRatingAverage `json:"data"`
}

type RatingResponse struct {
	Data int16 `json:"data"`
}

type AvatarCreatedResponse struct {
	Data string `json:"data"`
}

type WatchProgressResponse struct {
	Data *WatchProgress `json:"data"`
}

type UserListResponse struct {
	Data       []*UserProfile `json:"data"`
	TotalItems int            `json:"totalItems"`
	TotalPages int            `json:"totalPages"`
	Page       int            `json:"page"`
	Limit      int            `json:"limit"`
}
