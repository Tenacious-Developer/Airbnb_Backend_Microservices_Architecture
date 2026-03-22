package services

import (
	repositories "AuthInGo/db/repositories"
	"AuthInGo/models"
)

// RoleService defines the business logic contract for managing Role Based Access Control.
type RoleService interface {
	GetRoleById(id int64) (*models.Role, error)
	GetRoleByName(name string) (*models.Role, error)
	GetAllRoles() ([]*models.Role, error)
	CreateRole(name string, description string) (*models.Role, error)
	DeleteRoleById(id int64) error
	UpdateRole(id int64, name string, description string) (*models.Role, error)
	GetRolePermissions(roleId int64) ([]*models.RolePermission, error)
	AddPermissionToRole(roleId int64, permissionId int64) (*models.RolePermission, error)
	RemovePermissionFromRole(roleId int64, permissionId int64) error
	GetAllRolePermissions() ([]*models.RolePermission, error)
	AssignRoleToUser(userId int64, roleId int64) error
}

// RoleServiceImpl is the concrete implementation of the RoleService.
// It bundles interactions with multiple repositories (Roles, RolePermissions, and UserRoles)
// to perform complex access control business logic.
type RoleServiceImpl struct {
	roleRepository           repositories.RoleRepository
	rolePermissionRepository repositories.RolePermissionRepository
	userRoleRepository       repositories.UserRoleRepository
}

// NewRoleService acts as the factory to inject dependencies into the service layer.
func NewRoleService(roleRepo repositories.RoleRepository, rolePermissionRepo repositories.RolePermissionRepository, userRoleRepo repositories.UserRoleRepository) RoleService {
	return &RoleServiceImpl{
		roleRepository:           roleRepo,
		rolePermissionRepository: rolePermissionRepo,
		userRoleRepository:       userRoleRepo,
	}
}

// GetRoleById looks up a role simply by its primary key ID.
func (s *RoleServiceImpl) GetRoleById(id int64) (*models.Role, error) {
	return s.roleRepository.GetRoleById(id)
}

// GetRoleByName looks up a role by its unique name (e.g. 'admin', 'user').
func (s *RoleServiceImpl) GetRoleByName(name string) (*models.Role, error) {
	return s.roleRepository.GetRoleByName(name)
}

// GetAllRoles fetches all available roles. Used for administrative UIs.
func (s *RoleServiceImpl) GetAllRoles() ([]*models.Role, error) {
	return s.roleRepository.GetAllRoles()
}

// CreateRole delegates the creation of a new role configuration to the data layer.
func (s *RoleServiceImpl) CreateRole(name string, description string) (*models.Role, error) {
	return s.roleRepository.CreateRole(name, description)
}

// DeleteRoleById permanently deletes the role. Because of cascading foreign keys in the DB,
// deleting a role automatically nukes records in role_permissions and user_roles associated with it.
func (s *RoleServiceImpl) DeleteRoleById(id int64) error {
	return s.roleRepository.DeleteRoleById(id)
}

// UpdateRole alters the name and description of an existing role.
func (s *RoleServiceImpl) UpdateRole(id int64, name string, description string) (*models.Role, error) {
	return s.roleRepository.UpdateRole(id, name, description)
}

// GetRolePermissions gets all permissions granted to a specific role.
func (s *RoleServiceImpl) GetRolePermissions(roleId int64) ([]*models.RolePermission, error) {
	return s.rolePermissionRepository.GetRolePermissionByRoleId(roleId)
}

// AddPermissionToRole binds an action permission to a role.
func (s *RoleServiceImpl) AddPermissionToRole(roleId int64, permissionId int64) (*models.RolePermission, error) {
	return s.rolePermissionRepository.AddPermissionToRole(roleId, permissionId)
}

// RemovePermissionFromRole revokes an action permission from a role.
func (s *RoleServiceImpl) RemovePermissionFromRole(roleId int64, permissionId int64) error {
	return s.rolePermissionRepository.RemovePermissionFromRole(roleId, permissionId)
}

// GetAllRolePermissions returns every single mapped relation between roles and permissions.
func (s *RoleServiceImpl) GetAllRolePermissions() ([]*models.RolePermission, error) {
	return s.rolePermissionRepository.GetAllRolePermissions()
}

// AssignRoleToUser is a crucial method that connects users to their permission groups via the user_roles table.
func (s *RoleServiceImpl) AssignRoleToUser(userId int64, roleId int64) error {
	return s.userRoleRepository.AssignRoleToUser(userId, roleId)
}