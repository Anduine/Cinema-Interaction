package domain

import (
	"context"
	"net/http"

	"github.com/google/uuid"
)

type IFileStorage interface {
	Upload(ctx context.Context, bucketName string, objectName string, fileData []byte, contentType string) (string, error)
	Delete(ctx context.Context, bucketName string, objectName string) error
	ExtractObjectNameFromURL(fullURL string) string
}

type IInteractionRepository interface {
	GetCommentByID(ctx context.Context, commentID uuid.UUID) (*Comment, error)
	GetThreadedCommentsByMediaID(ctx context.Context, mediaID uuid.UUID, limit, offset int) ([]*Comment, int, error)
	GetTopLevelByMediaID(ctx context.Context, mediaID uuid.UUID, limit, offset int) ([]*Comment, int, error)
	CreateComment(ctx context.Context, comment *Comment) (*Comment, error)
	UpdateComment(ctx context.Context, commentID uuid.UUID, content string) error
	SoftDeleteComment(ctx context.Context, commentID uuid.UUID) error

	GetProfileByID(ctx context.Context, userID uuid.UUID) (*UserProfile, error)
	GetProfileByUsername(ctx context.Context, username string) (*UserProfile, error)
	UpsertProfile(ctx context.Context, profile *UserProfile) error
	UpdateAvatar(ctx context.Context, userID uuid.UUID, avatarURL string) error

	GetAverageByMedia(ctx context.Context, mediaID uuid.UUID) (*MediaRatingAverage, error)
	GetRatingByUserID(ctx context.Context, userID, mediaID uuid.UUID) (int16, error)
	UpsertRating(ctx context.Context, userID, mediaID uuid.UUID, score int16) error
	DeleteRating(ctx context.Context, userID, mediaID uuid.UUID) error

	GetListsStatus(ctx context.Context, userID uuid.UUID, mediaID uuid.UUID) (*MediaInLists, error)

	GetWatchLaterByUserID(ctx context.Context, userID uuid.UUID, limit, offset int) ([]*MediaItem, int, error)
	AddToWatchLater(ctx context.Context, userID uuid.UUID, mediaID uuid.UUID) error
	RemoveFromWatchLater(ctx context.Context, userID uuid.UUID, mediaID uuid.UUID) error

	GetFavoritesByUserID(ctx context.Context, userID uuid.UUID, limit, offset int) ([]*MediaItem, int, error)
	AddToFavorites(ctx context.Context, userID uuid.UUID, mediaID uuid.UUID) error
	RemoveFromFavorites(ctx context.Context, userID uuid.UUID, mediaID uuid.UUID) error

	GetHistoryByUserID(ctx context.Context, userID uuid.UUID, limit, offset int) ([]*MediaItem, int, error)
	GetWatchProgress(ctx context.Context, userID, mediaID, episodeID string, translationID int) (int, bool, error)
	UpsertWatchProgress(ctx context.Context, p *WatchProgress) error
	RemoveFromHistory(ctx context.Context, userID uuid.UUID, mediaID uuid.UUID) error

	GetUsersList(ctx context.Context, limit, offset int) ([]*UserProfile, int, error)
	CreateUserProfile(ctx context.Context, input *CreateUserProfileInput) error
	UpdateUser(ctx context.Context, input *UpdateUserInput) error
	DeleteUser(ctx context.Context, id uuid.UUID) (string, error)
}

type IInteractionService interface {
	GetCommentsByMediaID(ctx context.Context, mediaID uuid.UUID, page, limit int) (*PaginatedCommentsResponse, error)
	CreateComment(ctx context.Context, userID, mediaID uuid.UUID, parentID *uuid.UUID, content string) (*Comment, error)
	ReplyToComment(ctx context.Context, userID, parentID uuid.UUID, content string) (*Comment, error)
	UpdateComment(ctx context.Context, userID, commentID uuid.UUID, content string) error
	DeleteComment(ctx context.Context, userID, commentID uuid.UUID) error

	GetHistory(ctx context.Context, userID uuid.UUID, page, limit int) ([]*MediaItem, int, error)
	GetWatchProgress(ctx context.Context, userID uuid.UUID, mediaID, episodeID string, translationID int) (int, bool, error)
	SaveWatchProgress(ctx context.Context, userID uuid.UUID, input *UpdateProgressInput) error

	GetMediaInListsStatus(ctx context.Context, userID uuid.UUID, mediaID uuid.UUID) (*MediaInLists, error)
	GetListMedia(ctx context.Context, userID uuid.UUID, listName string, page, limit int) ([]*MediaItem, int, error)
	AddToList(ctx context.Context, userID uuid.UUID, listName string, mediaID uuid.UUID) error
	RemoveFromList(ctx context.Context, userID uuid.UUID, listName string, mediaID uuid.UUID) error

	GetPrivateProfile(ctx context.Context, userID uuid.UUID) (*UserProfile, error)
	GetPublicProfile(ctx context.Context, username string) (*UserProfile, error)
	UpdateProfile(ctx context.Context, userID uuid.UUID, input *UserProfile) error
	UploadAvatar(ctx context.Context, userID uuid.UUID, fileData []byte, contentType, fileExtension string) (string, error)
	DeleteAvatar(ctx context.Context, userID uuid.UUID) error

	GetMediaAverageRating(ctx context.Context, mediaID uuid.UUID) (*MediaRatingAverage, error)
	SetRating(ctx context.Context, userID, mediaID uuid.UUID, score int16) error
	RemoveRating(ctx context.Context, userID, mediaID uuid.UUID) error
}

type IInteractionHandler interface {
	GetMediaComments(w http.ResponseWriter, r *http.Request)
	CreateComment(w http.ResponseWriter, r *http.Request)
	ReplyToComment(w http.ResponseWriter, r *http.Request)
	UpdateComment(w http.ResponseWriter, r *http.Request)
	DeleteComment(w http.ResponseWriter, r *http.Request)

	GetHistory(w http.ResponseWriter, r *http.Request)
	GetProgress(w http.ResponseWriter, r *http.Request)
	UpdateProgress(w http.ResponseWriter, r *http.Request)
	RemoveFromHistory(w http.ResponseWriter, r *http.Request)

	GetListsStatus(w http.ResponseWriter, r *http.Request)
	AddToWatchLater(w http.ResponseWriter, r *http.Request)
	RemoveFromWatchLater(w http.ResponseWriter, r *http.Request)
	AddToFavorites(w http.ResponseWriter, r *http.Request)
	RemoveFromFavorites(w http.ResponseWriter, r *http.Request)

	GetPrivateProfile(w http.ResponseWriter, r *http.Request)
	GetPublicProfile(w http.ResponseWriter, r *http.Request)
	UpdateProfile(w http.ResponseWriter, r *http.Request)
	UploadAvatar(w http.ResponseWriter, r *http.Request)
	DeleteAvatar(w http.ResponseWriter, r *http.Request)

	GetMediaAverageRating(w http.ResponseWriter, r *http.Request)
	SetRating(w http.ResponseWriter, r *http.Request)
	RemoveRating(w http.ResponseWriter, r *http.Request)
}
