package s3

import (
    "bytes"
    "context"

    "github.com/aws/aws-sdk-go/aws"
    "github.com/aws/aws-sdk-go/service/s3"
)

func (c *Client) GetObject(ctx context.Context, key string) ([]byte, error) {
    resp, err := c.svc.GetObjectWithContext(ctx, &s3.GetObjectInput{
        Bucket: aws.String(c.bucket),
        Key:    aws.String(key),
    })
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()
    buf := new(bytes.Buffer)
    _, err = buf.ReadFrom(resp.Body)
    return buf.Bytes(), err
}
