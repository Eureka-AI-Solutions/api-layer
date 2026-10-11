package requests

type UpdateUserRoleRequest struct {
	Role string `json:"role"`
}

type BlockUserRequest struct {
	Blocked bool `json:"blocked"`
}
