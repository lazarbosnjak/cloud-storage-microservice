package application

import "sharing-service/internal/domain/model"

type UserClient interface {
	GetUsersByIds(ids []string) ([]*model.User, error)
}
