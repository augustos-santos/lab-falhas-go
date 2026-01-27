// internal/handlers/organization.go
package handlers

import (
	"encoding/json"
	"net/http"

	"lab-falhas-go/internal/model"
	"lab-falhas-go/internal/service"
)

type OrganizationHandler struct {
	Service *service.OrganizationService
}

func (h *OrganizationHandler) Create(w http.ResponseWriter, r *http.Request) {
	var o model.Organization
	json.NewDecoder(r.Body).Decode(&o)

	h.Service.Create(r.Context(), o)

	w.WriteHeader(http.StatusCreated)
}
