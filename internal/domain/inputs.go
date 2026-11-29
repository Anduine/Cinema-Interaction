package domain

import "github.com/google/uuid"

type AddToListInput struct {
	MediaID uuid.UUID `json:"mediaId"`
}

type ReplyCommentInput struct {
	Content string `json:"content"`
}

type UpdateCommentInput struct {
	Content string `json:"content"`
}

type CreateCommentInput struct {
	MediaID uuid.UUID `json:"mediaId"`
	Content string    `json:"content"`
}

type UpdateProfileInput struct {
	MediaID uuid.UUID `json:"mediaId"`
	Content string    `json:"content"`
}

type RatingInput struct {
	Score int16 `json:"score"`
}

type UpdateProgressInput struct {
	MediaID         string `json:"mediaId"`
	SeasonID        string `json:"seasonId"`
	EpisodeID       string `json:"episodeId"`
	TranslationID   int    `json:"translationId"`
	ProgressSeconds int    `json:"progressSeconds"`
	IsCompleted     bool   `json:"isCompleted"`
}

type CreateUserProfileInput struct {
	UserID    uuid.UUID `json:"userId"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	FirstName string    `json:"firstName"`
	LastName  string    `json:"lastName"`
}

type UpdateUserInput struct {
	UserID    uuid.UUID `json:"userId"`
	Password  string    `json:"password"`
	Email     string    `json:"email"`
	Username  string    `json:"username"`
	Role      string    `json:"role"`
	FirstName string    `json:"firstname"`
	LastName  string    `json:"lastname"`
	AvatarURL string    `json:"avatarURL,omitempty"`
	Bio       string    `json:"bio,omitempty"`
}
