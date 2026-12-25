package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"file-service/internal/domain/models"
	"file-service/internal/domain/repository"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type fileRepository struct {
	collection *mongo.Collection
}

func NewFileRepository(
	db *mongo.Database,
) repository.FileRepository {
	return &fileRepository{
		collection: db.Collection("files"),
	}
}

func (r *fileRepository) Create(
	ctx context.Context,
	file *models.FileMetadata,
) error {
	if file == nil {
		return fmt.Errorf("file metadata cannot be nil")
	}

	_, err := r.collection.InsertOne(ctx, file)

	if mongo.IsDuplicateKeyError(err) {
		return models.ErrFileAlreadyExists
	}

	if err != nil {
		return fmt.Errorf("failed to save file metadata: %w", err)
	}

	return nil
}

func (r *fileRepository) GetByID(
	ctx context.Context,
	id string,
) (*models.FileMetadata, error) {
	var file models.FileMetadata

	err := r.collection.FindOne(
		ctx,
		map[string]interface{}{"_id": id},
	).Decode(&file)

	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, models.ErrResourceNotFound
		}
		return nil, fmt.Errorf("failed to get file metadata: %w", err)
	}
	return &file, nil
}

func (r *fileRepository) Rename(
	ctx context.Context,
	id string,
	ownerID string,
	name string,
	updatedAt time.Time,
) error {
	result, err := r.collection.UpdateOne(
		ctx,
		bson.M{
			"_id":     id,
			"ownerId": ownerID,
		},
		bson.M{
			"$set": bson.M{
				"name":      name,
				"updatedAt": updatedAt,
			},
		},
	)
	if mongo.IsDuplicateKeyError(err) {
		return models.ErrFileAlreadyExists
	}

	if err != nil {
		return fmt.Errorf("failed to rename file: %w", err)
	}

	if result.MatchedCount == 0 {
		return models.ErrResourceNotFound
	}

	return nil
}

func (r *fileRepository) ListByParentID(
	ctx context.Context,
	parentID string,
	ownerID string,
) ([]*models.FileMetadata, error) {
	cursor, err := r.collection.Find(ctx, bson.M{
		"parentFolderId": parentID,
		"ownerId":        ownerID,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to list files: %w", err)
	}
	defer cursor.Close(ctx)

	var files []*models.FileMetadata
	if err := cursor.All(ctx, &files); err != nil {
		return nil, fmt.Errorf("failed to decode files: %w", err)
	}

	return files, nil
}

func (r *fileRepository) GetByIdentity(
	ctx context.Context,
	ownerID string,
	parentID string,
	name string,
	contentType string,
) (*models.FileMetadata, error) {
	var file models.FileMetadata

	err := r.collection.FindOne(
		ctx,
		bson.M{
			"ownerId":        ownerID,
			"parentFolderId": parentID,
			"name":           name,
			"contentType":    contentType,
		},
	).Decode(&file)

	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, models.ErrResourceNotFound
	}

	if err != nil {
		return nil, fmt.Errorf(
			"failed to find file by identity: %w",
			err,
		)
	}

	return &file, nil
}

func (r *fileRepository) UpdateVersion(
	ctx context.Context,
	file *models.FileMetadata,
	expectedUpdatedAt time.Time,
) error {
	if file == nil {
		return fmt.Errorf("file metadata cannot be nil")
	}

	result, err := r.collection.UpdateOne(
		ctx,
		bson.M{
			"_id":            file.ID,
			"ownerId":        file.OwnerID,
			"parentFolderId": file.ParentID,
			"name":           file.Name,
			"contentType":    file.ContentType,
			"updatedAt":      expectedUpdatedAt,
		},
		bson.M{
			"$set": bson.M{
				"size":        file.Size,
				"etag":        file.Etag,
				"contentType": file.ContentType,
				"storageKey":  file.StorageKey,
				"updatedAt":   file.UpdatedAt,
			},
		},
	)

	if err != nil {
		return fmt.Errorf(
			"failed to update file version: %w",
			err,
		)
	}

	if result.MatchedCount == 0 {
		return models.ErrFileVersionConflict
	}

	return nil
}

func EnsureFileIndexes(
	ctx context.Context,
	db *mongo.Database,
) error {
	indexes := db.Collection("files").Indexes()

	cursor, err := indexes.List(ctx)
	if err != nil {
		return fmt.Errorf("list file indexes: %w", err)
	}

	oldIndexName := ""
	for cursor.Next(ctx) {
		var index bson.M
		if err := cursor.Decode(&index); err != nil {
			_ = cursor.Close(ctx)
			return fmt.Errorf("decode file index: %w", err)
		}
		if name, _ := index["name"].(string); name == "unique_file_owner_parent_name" {
			oldIndexName = name
		}
	}
	if err := cursor.Err(); err != nil {
		_ = cursor.Close(ctx)
		return fmt.Errorf("list file indexes: %w", err)
	}
	if err := cursor.Close(ctx); err != nil {
		return fmt.Errorf("close file index cursor: %w", err)
	}

	if oldIndexName != "" {
		if err := indexes.DropOne(ctx, oldIndexName); err != nil {
			return fmt.Errorf("drop old file index: %w", err)
		}
	}

	_, err = indexes.CreateOne(
		ctx,
		mongo.IndexModel{
			Keys: bson.D{
				{Key: "ownerId", Value: 1},
				{Key: "parentFolderId", Value: 1},
				{Key: "name", Value: 1},
				{Key: "contentType", Value: 1},
			},
			Options: options.Index().
				SetUnique(true).
				SetName("unique_file_owner_parent_name_content_type"),
		},
	)

	if err != nil {
		return fmt.Errorf("create file indexes: %w", err)
	}

	return nil
}

func (r *fileRepository) ListAllStorageKeys(ctx context.Context) ([]string, error) {
	cursor, err := r.collection.Find(
		ctx,
		bson.M{},
		options.Find().SetProjection(bson.M{"storageKey": 1}),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to list storage keys: %w", err)
	}
	defer cursor.Close(ctx)

	var keys []string
	for cursor.Next(ctx) {
		var doc bson.M
		if err := cursor.Decode(&doc); err != nil {
			return nil, fmt.Errorf("failed to decode storage key: %w", err)
		}
		if key, ok := doc["storageKey"].(string); ok && key != "" {
			keys = append(keys, key)
		}
	}

	if err := cursor.Err(); err != nil {
		return nil, fmt.Errorf("cursor error: %w", err)
	}

	return keys, nil
}
