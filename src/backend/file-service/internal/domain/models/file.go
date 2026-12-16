package models

import "time"

const (
	StatusPending = "pending"
	StatusActive  = "active"
)

type FileMetadata struct {
	ID          string    `bson:"_id"`
	Name        string    `bson:"name"`
	Size        uint64    `bson:"size"`
	ContentType string    `bson:"contentType"`
	StorageKey  string    `bson:"storageKey"`
	ParentID    string    `bson:"parentFolderId"`
	OwnerID     string    `bson:"ownerId"`
	CreatedAt   time.Time `bson:"createdAt"`
	UpdatedAt   time.Time `bson:"updatedAt"`
	Status      string    `bson:"status"`
}

type UploadGrant struct {
	URL        string
	FormFileds map[string]string
}
