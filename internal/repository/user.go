// internal/repository/user.go
package repository

import (
	"context"
	"database/sql"

	"lab-falhas-go/internal/model"
)

type UserRepository struct {
	DB *sql.DB
}

func (r *UserRepository) Insert(ctx context.Context, u model.User) error {
	_, err := r.DB.Exec(
		"INSERT INTO users (id, name, organization_id) VALUES ($1,$2,$3)",
		u.ID, u.Name, u.OrganizationID,
	)
	return err
}
