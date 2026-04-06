package s3

import (
    "context"
    "fmt"

    "github.com/aws/aws-sdk-go/aws"
    "github.com/aws/aws-sdk-go/service/s3"
)

func (c *Client) CopyObject(ctx context.Context, sourceKey, destKey string) error {
    source := fmt.Sprintf("%s/%s", c.bucket, sourceKey)
    _, err := c.svc.CopyObjectWithContext(ctx, &s3.CopyObjectInput{
        Bucket:     aws.String(c.bucket),
        CopySource: aws.String(source),
        Key:        aws.String(destKey),
    })
    return err
}
