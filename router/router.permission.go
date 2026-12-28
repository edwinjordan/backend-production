package router

import (
	"github.com/edwinjordan/backend-production.git/app/usecase/usecase_permission"
	"github.com/edwinjordan/backend-production.git/repository/permission_repository"
	"github.com/go-playground/validator/v10"
	"github.com/gorilla/mux"
	"gorm.io/gorm"
)

func PermissionRouter(db *gorm.DB, validate *validator.Validate, router *mux.Router) {
	permissionRepo := permission_repository.New(db)
	permissionRoleRepo := permission_repository.NewPermissionRole(db)
	permissionController := usecase_permission.NewUseCase(permissionRepo, permissionRoleRepo, validate)
	// Permission Role Assignment
	router.HandleFunc("/api/permission/role/{roleId}", permissionController.FindByRole).Methods("GET")
}
