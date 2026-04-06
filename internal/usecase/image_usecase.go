package usecase

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/jpeg"
	"os"
	"path/filepath"
	"time"

	"github.com/disintegration/imaging"
	"s3-image/internal/core"
	"s3-image/internal/logger"
)

// ImageUseCase - интерфейс бизнес-логики
type ImageUseCase interface {
	ProcessAndUpload(ctx context.Context, localImagePath string) (*core.Image, error)
	GetAllUploaded(ctx context.Context) ([]core.Image, error)
	MoveToProcessed(ctx context.Context, imageKey string) error
	CompressImage(ctx context.Context, inputPath string, quality int) ([]byte, error)
}

type imageUseCase struct {
	repo       ImageRepository
	bucket     string
	log        logger.Logger
	compressor Compressor
}

func NewImageUseCase(repo ImageRepository, bucket string, log logger.Logger) ImageUseCase {
	return &imageUseCase{
		repo:   repo,
		bucket: bucket,
		log:    log,
	}
}

func (uc *imageUseCase) CompressImage(ctx context.Context, inputPath string, quality int) ([]byte, error) {
	file, err := os.Open(inputPath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	img, _, err := image.Decode(file)
	if err != nil {
		return nil, err
	}

	bounds := img.Bounds()
	width := bounds.Dx()

	if width > 1024 {
		newHeight := bounds.Dy() * 1024 / width
		img = imaging.Resize(img, 1024, newHeight, imaging.Lanczos)
	}

	buf := new(bytes.Buffer)
	err = jpeg.Encode(buf, img, &jpeg.Options{Quality: quality})
	return buf.Bytes(), err
}

func (uc *imageUseCase) ProcessAndUpload(ctx context.Context, localImagePath string) (*core.Image, error) {
	uc.log.InfoContext(ctx, "Starting image processing", "path", localImagePath)

	compressedData, err := uc.CompressImage(ctx, localImagePath, 85)
	if err != nil {
		uc.log.ErrorContext(ctx, "Failed to compress image", "error", err)
		return nil, fmt.Errorf("compress failed: %w", err)
	}

	filename := filepath.Base(localImagePath)
	key := fmt.Sprintf("uploads/%d_%s", time.Now().UnixNano(), filename)

	err = uc.repo.Upload(ctx, key, compressedData, "image/jpeg")
	if err != nil {
		uc.log.ErrorContext(ctx, "Failed to upload to S3", "error", err)
		return nil, fmt.Errorf("upload failed: %w", err)
	}

	uc.log.InfoContext(ctx, "Image uploaded successfully", "key", key)

	return &core.Image{
		ID:           key,
		OriginalName: filename,
		Key:          key,
		Size:         int64(len(compressedData)),
		ContentType:  "image/jpeg",
		UploadedAt:   time.Now(),
		Compressed:   true,
	}, nil
}

func (uc *imageUseCase) GetAllUploaded(ctx context.Context) ([]core.Image, error) {
	uc.log.DebugContext(ctx, "Listing all uploaded images")

	keys, err := uc.repo.List(ctx, "uploads/")
	if err != nil {
		uc.log.ErrorContext(ctx, "Failed to list objects", "error", err)
		return nil, err
	}

	var images []core.Image
	for _, key := range keys {
		images = append(images, core.Image{
			Key:        key,
			UploadedAt: time.Now(),
		})
	}
	return images, nil
}

func (uc *imageUseCase) MoveToProcessed(ctx context.Context, imageKey string) error {
	uc.log.InfoContext(ctx, "Moving image to processed", "source", imageKey)

	destKey := "processed/" + imageKey[len("uploads/"):]
	err := uc.repo.Move(ctx, imageKey, destKey)
	if err != nil {
		uc.log.ErrorContext(ctx, "Failed to move image", "error", err)
		return err
	}

	uc.log.InfoContext(ctx, "Image moved successfully", "dest", destKey)
	return nil
}
