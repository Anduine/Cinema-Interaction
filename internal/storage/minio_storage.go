package storage

import (
	"bytes"
	"context"
	"fmt"
	"interaction-service/internal/domain"
	"net/url"
	"strings"

	"github.com/minio/minio-go/v7"
)

type minioStorage struct {
	client   *minio.Client
	endpoint string // "http://localhost:9000"
}

func NewMinioStorage(client *minio.Client, endpoint string) domain.IFileStorage {
	return &minioStorage{
		client:   client,
		endpoint: endpoint,
	}
}

func (s *minioStorage) Upload(ctx context.Context, bucketName string, objectName string, fileData []byte, contentType string) (string, error) {
	reader := bytes.NewReader(fileData)
	fileSize := int64(len(fileData))

	_, err := s.client.PutObject(ctx, bucketName, objectName, reader, fileSize, minio.PutObjectOptions{
		ContentType: contentType,
	})
	if err != nil {
		return "", fmt.Errorf("failed to upload object to minio: %w", err)
	}

	fileURL := fmt.Sprintf("%s/%s", bucketName, objectName)
	return fileURL, nil
}

func (s *minioStorage) Delete(ctx context.Context, bucketName string, objectName string) error {
	err := s.client.RemoveObject(ctx, bucketName, objectName, minio.RemoveObjectOptions{})
	if err != nil {
		return fmt.Errorf("failed to delete object from minio: %w", err)
	}
	return nil
}

func (s *minioStorage) ExtractObjectNameFromURL(fullURL string) string {
	if fullURL == "" {
		return ""
	}

	parsedURL, err := url.Parse(fullURL)
	if err != nil {
		return ""
	}

	// шлях "public-bucket/avatars/user-123.jpg"
	path := parsedURL.Path

	// Розділяємо шлях максимум на дві частини за першим зустрічним слешем.
	// Частина 1: ім'я бакета ("public-bucket")
	// Частина 2: повне ім'я об'єкта зі всіма підпапками ("avatars/user-123.jpg")
	parts := strings.SplitN(path, "/", 2)

	// Якщо слешів у шляху взагалі не було або після бакета нічого немає
	if len(parts) < 2 || parts[1] == "" {
		return ""
	}

	// Повертаємо очищене ім'я об'єкта для подальшого видалення через MinIO SDK
	return parts[1]
}
