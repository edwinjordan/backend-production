package main

import (
	"log"
	"net/http"

	"github.com/edwinjordan/backend-production.git/config"
	"github.com/edwinjordan/backend-production.git/middleware"
	"github.com/edwinjordan/backend-production.git/pkg/helpers"
	"github.com/edwinjordan/backend-production.git/pkg/mysql"
	"github.com/edwinjordan/backend-production.git/router"
	"github.com/go-playground/validator/v10"
	"github.com/gorilla/mux"
	"github.com/rs/cors"
)

func main() {
	validate := validator.New()
	db := mysql.DBConnectGorm()

	route := mux.NewRouter()

	/* setting cors */
	corsOpt := cors.New(cors.Options{
		AllowedOrigins: []string{"*"},
		AllowedMethods: []string{
			http.MethodGet,
			http.MethodPost,
			http.MethodDelete,
			http.MethodPut,
		},
		AllowedHeaders: []string{
			"*",
		},
	})

	/* load middleware */
	// route.Use(middleware.Recovery)
	route.Use(middleware.Authentication)

	/* load router */
	router.LoginRouter(db, validate, route)
	router.PermissionRouter(db, validate, route)

	addr := config.GetEnv("HOST_ADDR")
	server := http.Server{
		Addr:    addr,
		Handler: corsOpt.Handler(route),
	}
	log.Printf("Server running on %s", addr)
	err := server.ListenAndServe()
	helpers.PanicIfError(err)
}
