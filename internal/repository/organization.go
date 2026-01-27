// internal/repository/organization.go
package repository

import (
	"context"
	"database/sql"

	"lab-falhas-go/internal/model"
)

type OrganizationRepository struct {
	DB *sql.DB
}

func (r *OrganizationRepository) Insert(ctx context.Context, o model.Organization) error {
	_, err := r.DB.Exec(
		"INSERT INTO organizations (id, name) VALUES ($1,$2)",
		o.ID, o.Name,
	)
	return err
}
