package models

import "time"

type ObjectInfo struct {
	Size         uint64
	ContentType  string
	Etag         string
	LastModified time.Time
}
