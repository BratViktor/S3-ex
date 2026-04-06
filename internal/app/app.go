package app

import (
	"context"
	stdhttp "net/http"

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
		return nil, err
	}

	log.Info("Starting application", "level", cfg.LogLevel)

	sess, err := session.NewSession(&aws.Config{
		Region:           aws.String("us-east-1"),
		Credentials:      credentials.NewStaticCredentials(cfg.S3AccessKey, cfg.S3SecretKey, ""),
		Endpoint:         aws.String(cfg.S3Endpoint),
		S3ForcePathStyle: aws.Bool(true),
		DisableSSL:       aws.Bool(!cfg.S3UseSSL),
	})
	if err != nil {
		return nil, err
	}

	s3Client := s3.New(sess)

	// Create bucket if not exists
	_, err = s3Client.HeadBucket(&s3.HeadBucketInput{Bucket: aws.String(cfg.S3Bucket)})
	if err != nil {
		_, err = s3Client.CreateBucket(&s3.CreateBucketInput{Bucket: aws.String(cfg.S3Bucket)})
		if err != nil {
			return nil, err
		}
	}

	repo := s3repo.NewClient(s3Client, cfg.S3Bucket)
	imageUC := usecase.NewImageUseCase(repo, cfg.S3Bucket, log)
	handler := handlers.NewServer(imageUC, log)

	server := &stdhttp.Server{
		Addr:    ":" + cfg.ServerPort,
		Handler: handler.Handler(),
	}

	return &App{
		server: server,
		config: cfg,
		log:    log,
	}, nil
}

func (a *App) Run(ctx context.Context) error {
	a.log.Info("Server starting", "port", a.config.ServerPort)
	if err := a.server.ListenAndServe(); err != nil && err != stdhttp.ErrServerClosed {
		return err
	}
	return nil
}

func (a *App) Shutdown(ctx context.Context) error {
	a.log.Info("Shutting down...")
	return a.server.Shutdown(ctx)
}
