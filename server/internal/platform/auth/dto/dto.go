package dto

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// LoginResult is the successful login response.
//
// View values:
//   - "platform" – super admin or any active platform role; TenantID/TenantName are empty.
//   - "tenant"   – user has an active role in at least one tenant; TenantID/TenantName
//     are set to the earliest (by created_at) active tenant with a role.
//   - "none"     – user has neither platform access nor any active tenant role.
type LoginResult struct {
	Token      string `json:"token"`
	UserName   string `json:"user_name"`
	View       string `json:"view"` // "platform" | "tenant" | "none"
	TenantID   string `json:"tenant_id,omitempty"`
	TenantName string `json:"tenant_name,omitempty"`
	Note       string `json:"note,omitempty"`
}
