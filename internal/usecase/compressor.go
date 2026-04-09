package usecase

import "context"

type Compressor interface {
	Compress(ctx context.Context, inputPath string, quality int) ([]byte, error)
}
