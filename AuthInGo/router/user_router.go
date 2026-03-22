package router

import (
	"AuthInGo/controllers"
	repo "AuthInGo/db/repositories"
	"AuthInGo/middlewares"

	"github.com/go-chi/chi/v5"
)

type UserRouter struct {
	userController     *controllers.UserController
	userRoleRepository repo.UserRoleRepository
}

func NewUserRouter(_userController *controllers.UserController, urr repo.UserRoleRepository) Router {
	return &UserRouter{
		userController:     _userController,
		userRoleRepository: urr,
	}
}

func (ur *UserRouter) Register(r chi.Router) {
	// RequireAnyRole requires the injected userRoleRepository to verify user roles securely
	r.With(middlewares.JWTAuthMiddleware, middlewares.RequireAnyRole(ur.userRoleRepository, "user", "admin")).Get("/profile", ur.userController.GetUserById)
	r.With(middlewares.UserCreateRequestValidator).Post("/signup", ur.userController.CreateUser)
	r.With(middlewares.UserLoginRequestValidator).Post("/login", ur.userController.LoginUser)
}