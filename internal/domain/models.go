package domain

import (
	"time"

	"github.com/google/uuid"
)

const (
	RoleUser  = "user"
	RoleAdmin = "admin"
)

type User struct {
	ID        uuid.UUID `json:"id"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type UserProfile struct {
	ID        uuid.UUID `json:"id"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	FirstName string    `json:"firstname"`
	LastName  string    `json:"lastname"`
	AvatarURL string    `json:"avatarURL,omitempty"`
	Bio       string    `json:"bio,omitempty"`
	UpdatedAt time.Time `json:"updatedAt"`
	CreatedAt time.Time `json:"createdAt"`
}

type Comment struct {
	ID        uuid.UUID      `json:"id"`
	UserID    uuid.UUID      `json:"userId"`
	MediaID   uuid.UUID      `json:"mediaId"`
	ParentID  *uuid.UUID     `json:"parentId,omitempty"`
	RootID    uuid.UUID      `json:"rootId"`
	Content   string         `json:"content"`
	CreatedAt time.Time      `json:"createdAt"`
	UpdatedAt time.Time      `json:"updatedAt"`
	Author    *CommentAuthor `json:"author"`
	Replies   []*Comment     `json:"replies,omitempty"`
}

type CommentAuthor struct {
	ID        uuid.UUID `json:"id"`
	Username  string    `json:"username"`
	AvatarURL string    `json:"avatarURL"`
}

type WatchProgress struct {
	UserID          string    `json:"userId"`
	MediaID         string    `json:"mediaId"`
	SeasonID        string    `json:"seasonId"`
	EpisodeID       string    `json:"episodeId"`
	TranslationID   int       `json:"translationId"`
	ProgressSeconds int       `json:"progressSeconds"`
	IsCompleted     bool      `json:"isCompleted"`
	UpdatedAt       time.Time `json:"updatedAt"`
}

type MediaRatingAverage struct {
	MediaID    uuid.UUID `json:"mediaId"`
	Average    float64   `json:"average"`
	TotalVotes int       `json:"totalVotes"`
}

type MediaItem struct {
	ID           uuid.UUID `json:"id"`
	CategoryName string    `json:"categoryName"`
	Title        string    `json:"title"`
	Slug         string    `json:"slug"`
	ReleaseYear  int       `json:"releaseYear"`
	Rating       float32   `json:"rating"`
	Status       string    `json:"status"`
	PosterURL    string    `json:"posterURL"`
	GenresNames  []string  `json:"genresNames"`
}

type MediaInLists struct {
	MediaID      uuid.UUID `json:"mediaId"`
	IsFavorite   bool      `json:"isFavorite"`
	IsWatchLater bool      `json:"isWatchLater"`
	IsHistory    bool      `json:"isHistory"`
}
