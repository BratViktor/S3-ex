package usecase

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"s3-image/internal/core"
	"s3-image/internal/logger"
)

const (
	maxWidth        = 1024
	defaultQuality  = 85
	uploadsPrefix   = "uploads/"
	processedPrefix = "processed/"
	contentTypeJPEG = "image/jpeg"
)

type ImageUseCase interface {
	ProcessAndUpload(ctx context.Context, localImagePath string) (*core.Image, error)
	GetAllUploaded(ctx context.Context) ([]core.Image, error)
	MoveToProcessed(ctx context.Context, imageKey string) error
}

type imageUseCase struct {
	repo       ImageRepository
	bucket     string
	log        logger.Logger
	compressor Compressor
}

func NewImageUseCase(
	repo ImageRepository,
	bucket string,
	log logger.Logger,
	compressor Compressor,
) ImageUseCase {
	return &imageUseCase{
		repo:       repo,
		bucket:     bucket,
		log:        log,
		compressor: compressor,
	}
}

func (uc *imageUseCase) ProcessAndUpload(ctx context.Context, localImagePath string) (*core.Image, error) {
	if localImagePath == "" {
		return nil, fmt.Errorf("empty image path")
	}

	now := time.Now()

	uc.log.InfoContext(ctx, "starting image processing", "path", localImagePath)

	compressedData, err := uc.compressor.Compress(ctx, localImagePath, defaultQuality)
	if err != nil {
		uc.log.ErrorContext(ctx, "compress failed",
			"path", localImagePath,
			"error", err,
		)
		return nil, fmt.Errorf("compress image: %w", err)
	}

	filename := filepath.Base(localImagePath)
	key := fmt.Sprintf("%s%d_%s", uploadsPrefix, now.UnixNano(), filename)

	if err := uc.repo.Upload(ctx, key, compressedData, contentTypeJPEG); err != nil {
		uc.log.ErrorContext(ctx, "upload failed",
			"path", localImagePath,
			"key", key,
			"error", err,
		)
		return nil, fmt.Errorf("upload to storage: %w", err)
	}

	uc.log.InfoContext(ctx, "image uploaded", "key", key)

	return &core.Image{
		ID:           key,
		OriginalName: filename,
		Key:          key,
		Size:         int64(len(compressedData)),
		ContentType:  contentTypeJPEG,
		UploadedAt:   now,
		Compressed:   true,
	}, nil
}

func (uc *imageUseCase) GetAllUploaded(ctx context.Context) ([]core.Image, error) {
	uc.log.DebugContext(ctx, "listing uploaded images")

	keys, err := uc.repo.List(ctx, uploadsPrefix)
	if err != nil {
		uc.log.ErrorContext(ctx, "list failed", "error", err)
		return nil, fmt.Errorf("list objects: %w", err)
	}

	images := make([]core.Image, 0, len(keys))

	for _, key := range keys {
		images = append(images, core.Image{
			Key: key,
		})
	}

	return images, nil
}

func (uc *imageUseCase) MoveToProcessed(ctx context.Context, imageKey string) error {
	if imageKey == "" {
		return fmt.Errorf("empty image key")
	}

	if !strings.HasPrefix(imageKey, uploadsPrefix) {
		return fmt.Errorf("invalid key: %s", imageKey)
	}

	uc.log.InfoContext(ctx, "moving image",
		"source", imageKey,
	)

	trimmed := strings.TrimPrefix(imageKey, uploadsPrefix)
	destKey := processedPrefix + trimmed

	if err := uc.repo.Move(ctx, imageKey, destKey); err != nil {
		uc.log.ErrorContext(ctx, "move failed",
			"source", imageKey,
			"dest", destKey,
			"error", err,
		)
		return fmt.Errorf("move object: %w", err)
	}

	uc.log.InfoContext(ctx, "image moved",
		"dest", destKey,
	)

	return nil
}
