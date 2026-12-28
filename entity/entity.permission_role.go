package entity

type PermissionRole struct {
	PermissionId int    `json:"permission_id"`
	RoleId       string `json:"role_id"`
}

type AssignPermissionRequest struct {
	RoleId        string `json:"role_id" validate:"required"`
	PermissionIds []int  `json:"permission_ids" validate:"required,min=1"`
}

type RevokePermissionRequest struct {
	RoleId       string `json:"role_id" validate:"required"`
	PermissionId int    `json:"permission_id" validate:"required"`
}
