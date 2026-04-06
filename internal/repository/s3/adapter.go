package s3

import "context"

func (c *Client) Upload(ctx context.Context, key string, data []byte, contentType string) error {
	return c.PutObject(ctx, key, data, contentType)
}

func (c *Client) List(ctx context.Context, prefix string) ([]string, error) {
	return c.ListObjects(ctx, prefix)
}

func (c *Client) Download(ctx context.Context, key string) ([]byte, error) {
	return c.GetObject(ctx, key)
}

func (c *Client) Move(ctx context.Context, sourceKey, destKey string) error {
	if err := c.CopyObject(ctx, sourceKey, destKey); err != nil {
		return err
	}
	return c.DeleteObject(ctx, sourceKey)
}

func (c *Client) Delete(ctx context.Context, key string) error {
	return c.DeleteObject(ctx, key)
}
