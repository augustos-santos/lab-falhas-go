// internal/handlers/user.go
package handlers

import (
	"encoding/json"
	"net/http"

	"lab-falhas-go/internal/model"
	"lab-falhas-go/internal/service"
)

type UserHandler struct {
	Service *service.UserService
}

func (h *UserHandler) Create(w http.ResponseWriter, r *http.Request) {
	var u model.User
	_ = json.NewDecoder(r.Body).Decode(&u) // ❌ ignora erro

	err := h.Service.Create(r.Context(), u)
	if err != nil {
		w.WriteHeader(http.StatusForbidden)
		w.Write([]byte("error"))
		return
	}

	w.WriteHeader(http.StatusCreated)
}
