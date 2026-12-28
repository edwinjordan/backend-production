package router

import (
	"github.com/edwinjordan/backend-production.git/app/usecase/usecase_user"
	"github.com/edwinjordan/backend-production.git/repository/user_repository"
	"github.com/go-playground/validator/v10"
	"github.com/gorilla/mux"
	"gorm.io/gorm"
)

func LoginRouter(db *gorm.DB, validate *validator.Validate, router *mux.Router) {
	userRepository := user_repository.New(db)
	userLogRepository := user_repository.NewLog(db)
	userController := usecase_user.NewUseCase(userRepository, userLogRepository, validate)

	router.HandleFunc("/api/auth/login", userController.DoLogin).Methods("POST")
	router.HandleFunc("/api/verify-token", userController.VerifyToken).Methods("GET")

}
