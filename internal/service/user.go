// internal/service/user.go
package service

import (
	"context"
	"errors"

	"lab-falhas-go/internal/etcd"
	"lab-falhas-go/internal/model"
	"lab-falhas-go/internal/repository"
)

type UserService struct {
	Repo *repository.UserRepository
}

func (s *UserService) Create(ctx context.Context, u model.User) error {
	if !etcd.HasPermission("create_user") {
		return errors.New("permission denied")
	}

	// ❌ goroutine vazando
	go func() {
		_ = s.Repo.Insert(context.Background(), u)
	}()

	// ❌ sucesso antes da persistência
	return nil
}
