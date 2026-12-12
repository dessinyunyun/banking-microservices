package server

import (
	"slices"

	fibermiddleware "github.com/dessinyunyun/go-common/fiberx/middleware"
	"github.com/dessinyunyun/go-common/fiberx/response"
	log "github.com/dessinyunyun/go-common/logging"
	"github.com/dessinyunyun/iam/config"
	apiRouter "github.com/dessinyunyun/iam/pkg/adapter/router"
	"github.com/dessinyunyun/iam/pkg/middleware"
	"github.com/dessinyunyun/iam/pkg/module/appauthorization"
	"github.com/dessinyunyun/iam/pkg/module/auth"
	"github.com/dessinyunyun/iam/pkg/module/iamsession"
	"github.com/dessinyunyun/iam/pkg/module/oidc"
	"github.com/dessinyunyun/iam/pkg/module/oidcclient"
	"github.com/dessinyunyun/iam/pkg/module/permission"
	"github.com/dessinyunyun/iam/pkg/module/role"
	rolehaspermission "github.com/dessinyunyun/iam/pkg/module/role/role_has_permission"
	"github.com/dessinyunyun/iam/pkg/module/user"
	userhasrole "github.com/dessinyunyun/iam/pkg/module/user/user_has_role"
	"github.com/dessinyunyun/iam/pkg/telemetry"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

func Routing(cfg *config.Config, db *gorm.DB, logger log.Logger, redisClients ...*redis.Client) *fiber.App {
	allowCredentials := len(cfg.Server.AllowedOrigins) > 0 && !slices.Contains(cfg.Server.AllowedOrigins, "*")

	app := fiber.New(fiber.Config{
		AppName:      cfg.App.Name,
		ErrorHandler: response.ErrorHandler(logger),
	})
	app.Use(telemetry.TraceRequests())
	app.Use(telemetry.MeasureRequests())
	app.Use(fibermiddleware.RequestContext)
	app.Use(fibermiddleware.RequestLogging(logger))
	app.Use(response.Recovery())
	app.Use(cors.New(cors.Config{
		AllowOrigins: cfg.Server.AllowedOrigins,
		AllowMethods: []string{
			fiber.MethodGet,
			fiber.MethodPost,
			fiber.MethodPut,
			fiber.MethodDelete,
			fiber.MethodOptions,
		},
		AllowHeaders: []string{
			fiber.HeaderAccept,
			fiber.HeaderAuthorization,
			fiber.HeaderContentType,
			"X-CSRF-Token",
			fibermiddleware.HeaderCorrelationID,
			"traceparent",
			"tracestate",
		},
		ExposeHeaders: []string{
			fiber.HeaderLink,
			fibermiddleware.HeaderRequestID,
			fibermiddleware.HeaderCorrelationID,
		},
		AllowCredentials: allowCredentials,
		MaxAge:           300,
	}))

	app.Get("/", func(c fiber.Ctx) error {
		c.Type("html")
		return c.SendString("<html><head><title>IAM/RBAC Service</title></head><body>IAM/RBAC Service</body></html>")
	})
	apiRouter.RegisterHealth(app)

	userService := user.NewService(cfg, logger, user.NewRepository(db))
	roleService := role.NewService(cfg, logger, role.NewRepository(db))
	userHasRoleService := userhasrole.NewService(cfg, logger, userhasrole.NewRepository(db))
	permissionService := permission.NewService(cfg, logger, permission.NewRepository(db))
	roleHasPermissionService := rolehaspermission.NewService(cfg, logger, rolehaspermission.NewRepository(db))
	authService := auth.NewService(
		cfg,
		logger,
		userService,
		userHasRoleService,
		roleHasPermissionService,
		auth.NewRepository(db),
	)
	oidcClientService := oidcclient.NewService(oidcclient.NewRepository(db))
	applicationAuthorizationService := appauthorization.NewService(
		appauthorization.NewRepository(db),
		oidcClientService,
		userService,
	)
	var redisClient *redis.Client
	if len(redisClients) > 0 {
		redisClient = redisClients[0]
	}
	protocolConfig := oidcConfiguration(cfg)
	oidcService := oidc.NewService(
		protocolConfig,
		logger,
		oidcClientService,
		oidc.NewRepository(redisClient),
		applicationAuthorizationService,
		oidc.NewSigner(protocolConfig),
	)
	iamSessionService := iamsession.NewService(
		protocolConfig,
		iamsession.NewRepository(redisClient),
		userService,
		authService,
		oidcService,
	)

	authMiddleware := middleware.NewAuthMiddleware(cfg, logger, authService)
	permissionMiddleware := middleware.NewPermissionMiddleware(permissionService)
	apiRouter.RegisterHandlersOIDC(
		app,
		oidcService,
		iamSessionService,
		protocolConfig,
	)

	api := app.Group("/api/v1", fibermiddleware.APIVersion("v1"))
	apiRouter.RegisterHandlersIAMBrowserSession(api, iamSessionService, protocolConfig)
	apiRouter.RegisterHandlersUser(api, authMiddleware, permissionMiddleware, userService, userHasRoleService)
	apiRouter.RegisterHandlersAuth(api, authService)
	apiRouter.RegisterHandlersRole(api, authMiddleware, permissionMiddleware, roleService, roleHasPermissionService, userHasRoleService)
	apiRouter.RegisterHandlersPermission(api, authMiddleware, permissionMiddleware, permissionService)
	apiRouter.RegisterHandlersOIDCClientAuthorization(api, authMiddleware, permissionMiddleware, oidcClientService, applicationAuthorizationService)

	return app
}

func oidcConfiguration(cfg *config.Config) *config.OIDC {
	if cfg != nil && cfg.OIDC != nil {
		return cfg.OIDC
	}
	return &config.OIDC{
		Issuer:                       "http://localhost:8080",
		AuthorizationEndpointPath:    "/authorize",
		TokenEndpointPath:            "/token",
		EndSessionEndpointPath:       "/oidc/logout",
		JWKSPath:                     "/jwks.json",
		IAMFrontendLoginURL:          "http://localhost:5173/signin",
		AuthorizationTransactionTTL:  300,
		AuthorizationCodeTTL:         60,
		AccessTokenTTL:               900,
		BrowserSessionTTL:            28800,
		BrowserSessionCookieName:     "iam_browser_session",
		BrowserSessionCookieSameSite: "Lax",
	}
}
