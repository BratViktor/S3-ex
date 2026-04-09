package s3

import (
	"bytes"
	"context"
	"fmt"
	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/service/s3"
	"net/url"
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
func (c *Client) PutObject(ctx context.Context, key string, data []byte, contentType string) error {
	_, err := c.svc.PutObjectWithContext(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(c.bucket),
		Key:         aws.String(key),
		Body:        bytes.NewReader(data),
		ContentType: aws.String(contentType),
	})
	if err != nil {
		return fmt.Errorf("put object %s: %w", key, err)
	}
	return nil
}
func (c *Client) ListObjects(ctx context.Context, prefix string) ([]string, error) {
	resp, err := c.svc.ListObjectsV2WithContext(ctx, &s3.ListObjectsV2Input{
		Bucket: aws.String(c.bucket),
		Prefix: aws.String(prefix),
	})
	if err != nil {
		return nil, fmt.Errorf("list objects: %w", err)
	}

	keys := make([]string, 0, len(resp.Contents))

	for _, obj := range resp.Contents {
		if obj.Key != nil {
			keys = append(keys, *obj.Key)
		}
	}

	return keys, nil
}
func (c *Client) GetObject(ctx context.Context, key string) ([]byte, error) {
	resp, err := c.svc.GetObjectWithContext(ctx, &s3.GetObjectInput{
		Bucket: aws.String(c.bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		return nil, fmt.Errorf("get object %s: %w", key, err)
	}
	defer resp.Body.Close()

	var buf bytes.Buffer
	if _, err := buf.ReadFrom(resp.Body); err != nil {
		return nil, fmt.Errorf("read object body: %w", err)
	}

	return buf.Bytes(), nil
}
func (c *Client) DeleteObject(ctx context.Context, key string) error {
	_, err := c.svc.DeleteObjectWithContext(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(c.bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		return fmt.Errorf("delete object %s: %w", key, err)
	}
	return nil
}
func (c *Client) CopyObject(ctx context.Context, sourceKey, destKey string) error {
	// ⚠️ AWS требует URL encoding
	source := url.PathEscape(fmt.Sprintf("%s/%s", c.bucket, sourceKey))

	_, err := c.svc.CopyObjectWithContext(ctx, &s3.CopyObjectInput{
		Bucket:     aws.String(c.bucket),
		CopySource: aws.String(source),
		Key:        aws.String(destKey),
	})
	if err != nil {
		return fmt.Errorf("copy object: %w", err)
	}

	return nil
}
func (c *Client) Upload(ctx context.Context, key string, data []byte, contentType string) error {
	if err := c.PutObject(ctx, key, data, contentType); err != nil {
		return fmt.Errorf("put object %s: %w", key, err)
	}
	return nil
}

func (c *Client) List(ctx context.Context, prefix string) ([]string, error) {
	keys, err := c.ListObjects(ctx, prefix)
	if err != nil {
		return nil, fmt.Errorf("list objects with prefix %s: %w", prefix, err)
	}
	return keys, nil
}

func (c *Client) Download(ctx context.Context, key string) ([]byte, error) {
	data, err := c.GetObject(ctx, key)
	if err != nil {
		return nil, fmt.Errorf("get object %s: %w", key, err)
	}
	return data, nil
}

func (c *Client) Move(ctx context.Context, sourceKey, destKey string) error {
	if err := c.CopyObject(ctx, sourceKey, destKey); err != nil {
		return fmt.Errorf("copy %s to %s: %w", sourceKey, destKey, err)
	}

	if err := c.DeleteObject(ctx, sourceKey); err != nil {
		return fmt.Errorf("delete source %s after copy: %w", sourceKey, err)
	}

	return nil
}

func (c *Client) Delete(ctx context.Context, key string) error {
	if err := c.DeleteObject(ctx, key); err != nil {
		return fmt.Errorf("delete object %s: %w", key, err)
	}
	return nil
}
