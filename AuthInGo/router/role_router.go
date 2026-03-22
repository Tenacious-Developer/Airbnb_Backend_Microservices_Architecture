package router

import (
	"AuthInGo/controllers"
	repo "AuthInGo/db/repositories"
	"AuthInGo/middlewares"

	"github.com/go-chi/chi/v5"
)

type RoleRouter struct {
	roleController     *controllers.RoleController
	userRoleRepository repo.UserRoleRepository
}

func NewRoleRouter(_roleController *controllers.RoleController, urr repo.UserRoleRepository) Router {
	return &RoleRouter{
		roleController:     _roleController,
		userRoleRepository: urr,
	}
}

func (rr *RoleRouter) Register(r chi.Router) {
	// Role CRUD operations
	r.Get("/roles/{id}", rr.roleController.GetRoleById)
	r.Get("/roles", rr.roleController.GetAllRoles)
	r.With(middlewares.CreateRoleRequestValidator).Post("/roles", rr.roleController.CreateRole)
	r.With(middlewares.UpdateRoleRequestValidator).Put("/roles/{id}", rr.roleController.UpdateRole)
	r.Delete("/roles/{id}", rr.roleController.DeleteRole)

	// Role permissions operations
	r.Get("/roles/{id}/permissions", rr.roleController.GetRolePermissions)
	r.With(middlewares.AssignPermissionRequestValidator).Post("/roles/{id}/permissions", rr.roleController.AssignPermissionToRole)
	r.With(middlewares.RemovePermissionRequestValidator).Delete("/roles/{id}/permissions", rr.roleController.RemovePermissionFromRole)
	r.Get("/role-permissions", rr.roleController.GetAllRolePermissions)
	
	// Inject the userRoleRepository into the initialization of the RequireAllRoles middleware
	r.With(middlewares.JWTAuthMiddleware, middlewares.RequireAllRoles(rr.userRoleRepository, "admin")).Post("/roles/{userId}/assign/{roleId}", rr.roleController.AssignRoleToUser)
}