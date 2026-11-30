package bootstrap

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"Go-React-Admin/server/internal/apps/demo"
	"Go-React-Admin/server/internal/config"
	"Go-React-Admin/server/internal/module"
	platformApp "Go-React-Admin/server/internal/platform/app"
	platformAudit "Go-React-Admin/server/internal/platform/audit"
	platformAuth "Go-React-Admin/server/internal/platform/auth"
	platformIAM "Go-React-Admin/server/internal/platform/iam"
	platformSetup "Go-React-Admin/server/internal/platform/setup"
	setupmodel "Go-React-Admin/server/internal/platform/setup/model"
	platformTenant "Go-React-Admin/server/internal/platform/tenant"
	"Go-React-Admin/server/internal/shared/authjwt"
	"Go-React-Admin/server/internal/shared/db"
	"Go-React-Admin/server/internal/shared/middleware"
	"Go-React-Admin/server/internal/shared/migrate"
	"Go-React-Admin/server/internal/shared/response"
)

func NewRouter(cfg *config.Config, holder *db.Holder) *gin.Engine {
	if holder == nil {
		holder = db.NewHolder(nil)
	}
	gdb := holder.Get()

	// Run migrations if the database is already connected at boot (DSN was
	// persisted from a previous setup).  Errors are fatal – the service must
	// not start in a degraded state.
	//
	// IMPORTANT: Run GORM AutoMigrate first to ensure core tables (platform_users,
	// sys_setup, tenants) exist before the versioned SQL migrations run.
	// Migration 002 references platform_users; without this, it would panic on a
	// fresh database that has a DSN but has never been fully initialized.
	if gdb != nil {
		if err := gdb.AutoMigrate(
			&setupmodel.SysSetup{},
			&setupmodel.PlatformUser{},
			&setupmodel.Tenant{},
		); err != nil {
			slog.Error("auto-migrate core tables failed on startup", "err", err)
			panic("core table migration failed: " + err.Error())
		}
		if err := migrate.Run(gdb); err != nil {
			slog.Error("auto-migration failed on startup", "err", err)
			panic("migration failed: " + err.Error())
		}
		slog.Info("migrations ok")
	}

	gin.SetMode(cfg.Server.Mode)
	r := gin.New()
	r.Use(gin.Recovery(), middleware.RequestID(), middleware.CORS(cfg.CORS.AllowOrigins))

	r.GET("/healthz", func(c *gin.Context) {
		response.OK(c, gin.H{"status": "up", "database": holder.Get() != nil})
	})

	deps := module.Deps{
		Config:   cfg,
		DB:       gdb,
		DBHolder: holder,
		JWT:      authjwt.NewManager(cfg.Auth.JWTSecret, cfg.Auth.TokenTTLHours),
	}

	// IAM module is created first so its service can be used as the
	// permission checker by all other modules.
	iamMod := platformIAM.NewModule(deps)
	deps.IAMChecker = iamMod.Svc()

	api := r.Group("/api/v1")
	mp := module.MountPoints{
		Public:  api.Group(""),
		Secured: api.Group(""),
	}
	mp.Secured.Use(middleware.AuthJWT(deps.JWT, cfg.Server.Mode == "debug"))

	modules := []module.Module{
		platformSetup.NewModule(deps),
		platformAuth.NewModule(deps),
		platformTenant.NewModule(deps),
		platformApp.NewModule(deps),
		iamMod,
		platformAudit.NewModule(deps),
		demo.NewModule(deps),
	}

	names := make([]string, 0, len(modules))
	for _, m := range modules {
		m.RegisterHTTP(mp, deps)
		names = append(names, m.Name())
	}

	r.NoRoute(func(c *gin.Context) {
		response.Fail(c, http.StatusNotFound, 40400, "route not found")
	})

	slog.Info("modules registered", "modules", names, "db", gdb != nil)
	return r
}
