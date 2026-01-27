// cmd/api/main.go
package main

import (
	"log"
	"net/http"

	"lab-falhas-go/internal/db"
	"lab-falhas-go/internal/etcd"
	"lab-falhas-go/internal/handlers"
	"lab-falhas-go/internal/repository"
	"lab-falhas-go/internal/service"
)

func main() {
	etcd.Init()

	database := db.Connect()

	userRepo := &repository.UserRepository{DB: database}
	orgRepo := &repository.OrganizationRepository{DB: database}

	userService := &service.UserService{Repo: userRepo}
	orgService := &service.OrganizationService{Repo: orgRepo}

	userHandler := &handlers.UserHandler{Service: userService}
	orgHandler := &handlers.OrganizationHandler{Service: orgService}

	http.HandleFunc("/users", userHandler.Create)
	http.HandleFunc("/orgs", orgHandler.Create)

	log.Println("API running on :8080")
	http.ListenAndServe(":8080", nil)
}
