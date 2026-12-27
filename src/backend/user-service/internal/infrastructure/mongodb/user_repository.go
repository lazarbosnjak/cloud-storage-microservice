package mongodb

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"user-service/internal/domain"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type UserRepository struct {
	collection *mongo.Collection
	logger     *slog.Logger
}

func NewUserRepository(db *mongo.Database, logger *slog.Logger) *UserRepository {
	return &UserRepository{
		collection: db.Collection("user"),
		logger:     logger,
	}
}

func (r *UserRepository) Create(ctx context.Context, user domain.User) error {
	_, err := r.collection.InsertOne(ctx, user)
	if err != nil {
		return fmt.Errorf("mongo insert user error: %w", err)
	}

	return nil
}

func (r *UserRepository) GetUsersByIds(
	ctx context.Context,
	userIDs []string,
) ([]domain.User, error) {
	filter := bson.M{
		"_id": bson.M{"$in": userIDs},
	}

	opts := options.Find().
		SetProjection(bson.M{
			"_id":       1,
			"email":     1,
			"firstName": 1,
			"lastName":  1,
		})

	cursor, err := r.collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, fmt.Errorf("get users by ids: %w", err)
	}

	users := make([]domain.User, 0, len(userIDs))

	if err := cursor.All(ctx, &users); err != nil {
		return nil, fmt.Errorf("decode users by ids: %w", err)
	}

	return users, nil
}

func (r *UserRepository) GetStorage(
	ctx context.Context,
	userID string,
) (domain.StorageInfo, error) {
	var result struct {
		Quota *int64 `bson:"storageQuota"`
		Used  *int64 `bson:"storageUsed"`
	}

	err := r.collection.FindOne(
		ctx,
		bson.M{"_id": userID},
	).Decode(&result)

	if errors.Is(err, mongo.ErrNoDocuments) {
		return domain.StorageInfo{}, domain.ErrUserNotFound
	}

	if err != nil {
		return domain.StorageInfo{}, fmt.Errorf("get user storage: %w", err)
	}

	if result.Quota == nil || result.Used == nil {
		return domain.StorageInfo{}, domain.ErrStorageNotInitialized
	}

	if *result.Quota <= 0 || *result.Used < 0 {
		return domain.StorageInfo{}, domain.ErrInvalidStorageUsage
	}

	return domain.StorageInfo{
		Quota: *result.Quota,
		Used:  *result.Used,
	}, nil
}

func (r *UserRepository) SetStorageUsage(ctx context.Context, userID string, used int64, expectedUsed int64) (domain.StorageInfo, error) {
	filter := bson.M{
		"_id":          userID,
		"storageUsed":  expectedUsed,
		"storageQuota": bson.M{"$type": "long", "$gt": int64(0)},
		"$expr": bson.M{
			"$and": bson.A{
				bson.M{"$gte": bson.A{used, int64(0)}},
				bson.M{"$lte": bson.A{used, "$storageQuota"}},
			},
		},
	}
	update := bson.M{"$set": bson.M{"storageUsed": used}}
	opts := options.FindOneAndUpdate().SetReturnDocument(options.After)

	var storage domain.StorageInfo
	err := r.collection.FindOneAndUpdate(ctx, filter, update, opts).Decode(&storage)
	if err == nil {
		// THIS IS WHERE STORAGE IS RETURNED SUCCESSFULLY
		return storage, nil
	}
	if !errors.Is(err, mongo.ErrNoDocuments) {
		return domain.StorageInfo{}, fmt.Errorf("set storage usage: %w", err)
	}

	current, getErr := r.GetStorage(ctx, userID)
	if getErr != nil {
		return domain.StorageInfo{}, getErr
	}

	if used < 0 || used > current.Quota {
		if used < 0 {
			return domain.StorageInfo{}, domain.ErrInvalidStorageUsage
		}
		return domain.StorageInfo{}, domain.ErrInsufficientStorage
	}

	return domain.StorageInfo{}, domain.ErrStorageConflict
}
