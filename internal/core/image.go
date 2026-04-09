package core

import "time"

type Image struct {
	ID           string
	OriginalName string
	Key          string
	Size         int64
	ContentType  string
	UploadedAt   time.Time
	Compressed   bool
}
