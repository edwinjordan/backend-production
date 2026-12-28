package repository

import (
	"context"

	"github.com/edwinjordan/backend-production.git/entity"
)

type UserRepository interface {
	FindById(ctx context.Context, user entity.User, userId string) (entity.User, error)
	FindAll(ctx context.Context) []entity.User
	FindSpesificData(ctx context.Context, where entity.User) []entity.User
}
