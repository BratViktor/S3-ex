package usecase

import "context"

type ImageRepository interface {
	Upload(ctx context.Context, key string, data []byte, contentType string) error
	List(ctx context.Context, prefix string) ([]string, error)
	Download(ctx context.Context, key string) ([]byte, error)
	Move(ctx context.Context, sourceKey, destKey string) error
	Delete(ctx context.Context, key string) error
}
