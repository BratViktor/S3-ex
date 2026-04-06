package s3

import (
	"github.com/aws/aws-sdk-go/service/s3"
)

type Client struct {
	svc    *s3.S3
	bucket string
}

func NewClient(svc *s3.S3, bucket string) *Client {
	return &Client{
		svc:    svc,
		bucket: bucket,
	}
}
