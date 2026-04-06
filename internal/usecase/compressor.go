package usecase

import "context"

// Compressor - интерфейс для сжатия изображений
type Compressor interface {
	Compress(ctx context.Context, inputPath string, quality int) ([]byte, error)
}
