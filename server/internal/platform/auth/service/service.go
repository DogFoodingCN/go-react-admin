package service

import (
	"context"
	"errors"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"Go-React-Admin/server/internal/platform/auth/dto"
	"Go-React-Admin/server/internal/platform/auth/repo"
	"Go-React-Admin/server/internal/shared/authjwt"
)

var (
	ErrInvalidCredentials = errors.New("invalid username or password")
	ErrAuthUnavailable    = errors.New("auth unavailable: database not ready")
)

type Service struct {
	jwt  *authjwt.Manager
	repo *repo.Repo
}

func New(jwtMgr *authjwt.Manager, r *repo.Repo) *Service {
	return &Service{jwt: jwtMgr, repo: r}
}

// Login verifies platform_users credentials and returns a LoginResult with view context.
//
// View logic (ADR-0005):
//   - super admin or any active platform role → view=platform; JWT tenant="" (no tenant hint)
//   - otherwise, earliest active tenant with active role → view=tenant; JWT tenant=""
//   - otherwise (no platform access, no tenant role) → view=none; JWT tenant=""
//
// The JWT does not carry tenant information (ADR-0005): the client must
// supply X-Tenant-Id on each request.
func (s *Service) Login(ctx context.Context, req dto.LoginRequest) (*dto.LoginResult, error) {
	if s.repo == nil || !s.repo.HasUsersTable() {
		return s.loginStub(req)
	}

	n, err := s.repo.CountUsers(ctx)
	if err != nil {
		return nil, err
	}
	if n == 0 {
		return nil, ErrAuthUnavailable
	}

	user, err := s.repo.FindByUsername(ctx, req.Username)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return nil, ErrInvalidCredentials
	}

	// Determine view: platform access takes priority.
	isPlatform, err := s.repo.IsSuperAdminOrHasPlatformRole(ctx, user.ID)
	if err != nil {
		return nil, err
	}

	// JWT is signed without a tenant (ADR-0005: tenant is request-header only).
	token, err := s.jwt.Sign(user.ID, user.Username, "")
	if err != nil {
		return nil, err
	}

	if isPlatform {
		return &dto.LoginResult{
			Token:    token,
			UserName: user.Username,
			View:     "platform",
			// TenantID/TenantName intentionally empty for platform view.
		}, nil
	}

	// Try to find the earliest active tenant where the user has an active role.
	tenantID, tenantName, err := s.repo.FindEarliestActiveTenantWithRole(ctx, user.ID)
	if err != nil {
		return nil, err
	}

	if tenantID != "" {
		return &dto.LoginResult{
			Token:      token,
			UserName:   user.Username,
			View:       "tenant",
			TenantID:   tenantID,
			TenantName: tenantName,
		}, nil
	}

	// No platform access and no tenant role.
	return &dto.LoginResult{
		Token:    token,
		UserName: user.Username,
		View:     "none",
	}, nil
}

func (s *Service) loginStub(req dto.LoginRequest) (*dto.LoginResult, error) {
	// Stub login (pre-setup): no DB, return platform view for any credentials.
	token, err := s.jwt.Sign("user-"+req.Username, req.Username, "")
	if err != nil {
		return nil, err
	}
	return &dto.LoginResult{
		Token:    token,
		UserName: req.Username,
		View:     "platform",
		Note:     "example login only; wire IAM later",
	}, nil
}
