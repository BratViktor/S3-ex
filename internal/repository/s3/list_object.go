package s3

import (
    "context"

    "github.com/aws/aws-sdk-go/aws"
    "github.com/aws/aws-sdk-go/service/s3"
)

func (c *Client) ListObjects(ctx context.Context, prefix string) ([]string, error) {
    resp, err := c.svc.ListObjectsV2WithContext(ctx, &s3.ListObjectsV2Input{
        Bucket: aws.String(c.bucket),
        Prefix: aws.String(prefix),
    })
    if err != nil {
        return nil, err
    }
    var keys []string
    for _, obj := range resp.Contents {
        keys = append(keys, *obj.Key)
    }
    return keys, nil
}
