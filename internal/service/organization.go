// internal/service/organization.go
package service

import (
	"context"

	"lab-falhas-go/internal/model"
	"lab-falhas-go/internal/repository"
)

type OrganizationService struct {
	Repo *repository.OrganizationRepository
}

func (s *OrganizationService) Create(ctx context.Context, o model.Organization) error {
	return s.Repo.Insert(ctx, o)
}
