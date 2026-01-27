// internal/model/models.go
package model

type Organization struct {
	ID   string
	Name string
}

type User struct {
	ID             string
	Name           string
	OrganizationID string
}
