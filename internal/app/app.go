package app

import (
	"context"
	"fmt"
	stdhttp "net/http"
	"time"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/credentials"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/s3"

	"s3-image/internal/config"
	"s3-image/internal/controller/handlers"
	"s3-image/internal/logger"
	s3repo "s3-image/internal/repository/s3"
	"s3-image/internal/usecase"
)

type App struct {
	server *stdhttp.Server
	config *config.Config
	log    logger.Logger
}

func New(cfg *config.Config) (*App, error) {
	log, err := logger.NewZapLogger(cfg.LogLevel, cfg.LogDevMode)
	if err != nil {
		return nil, fmt.Errorf("init logger: %w", err)
	}

	log.Info("starting application", "level", cfg.LogLevel)

	sess, err := session.NewSession(&aws.Config{
		Region:           aws.String("us-east-1"),
		Credentials:      credentials.NewStaticCredentials(cfg.S3AccessKey, cfg.S3SecretKey, ""),
		Endpoint:         aws.String(cfg.S3Endpoint),
		S3ForcePathStyle: aws.Bool(true),
		DisableSSL:       aws.Bool(!cfg.S3UseSSL),
	})
	if err != nil {
		return nil, fmt.Errorf("create aws session: %w", err)
	}

	s3Client := s3.New(sess)

	// ensure bucket exists
	if err := ensureBucket(s3Client, cfg.S3Bucket); err != nil {
		return nil, fmt.Errorf("ensure bucket: %w", err)
	}

	repo := s3repo.NewClient(s3Client, cfg.S3Bucket)

	compressor := &usecase.DefaultCompressor{}

	imageUC := usecase.NewImageUseCase(repo, cfg.S3Bucket, log, compressor)

	handler := handlers.NewServer(imageUC, log)

	server := &stdhttp.Server{
		Addr:              ":" + cfg.ServerPort,
		Handler:           handler.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	return &App{
		server: server,
		config: cfg,
		log:    log,
	}, nil
}

func ensureBucket(client *s3.S3, bucket string) error {
	_, err := client.HeadBucket(&s3.HeadBucketInput{Bucket: aws.String(bucket)})
	if err == nil {
		return nil
	}

	_, err = client.CreateBucket(&s3.CreateBucketInput{Bucket: aws.String(bucket)})
	if err != nil {
		return fmt.Errorf("create bucket: %w", err)
	}

	return nil
}

func (a *App) Run(ctx context.Context) error {
	a.log.Info("server starting", "port", a.config.ServerPort)

	if err := a.server.ListenAndServe(); err != nil && err != stdhttp.ErrServerClosed {
		return fmt.Errorf("server error: %w", err)
	}
	return nil
}

func (a *App) Shutdown(ctx context.Context) error {
	a.log.Info("shutting down")
	return a.server.Shutdown(ctx)
}
