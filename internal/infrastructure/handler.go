package infrastructure

import (
	"net/http"
	"time"

	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"
	"connectrpc.com/grpchealth/v2"
	"connectrpc.com/grpcreflect/v2"
	"connectrpc.com/validate"
	"github.com/go-redis/redis_rate/v10"
	"github.com/redis/go-redis/v9"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"github.com/anchoranger/harbour/internal/infrastructure/email"

	"github.com/anchoranger/harbour/gen/harbour/file/v1/filev1connect"
	filehandler "github.com/anchoranger/harbour/internal/application/file"
	"github.com/anchoranger/harbour/internal/infrastructure/file"

	"github.com/anchoranger/harbour/gen/harbour/incident/v1/incidentv1connect"
	cargohandler "github.com/anchoranger/harbour/internal/application/cargo/handlers"
	containerhandler "github.com/anchoranger/harbour/internal/application/container/handlers"

	"github.com/anchoranger/harbour/gen/harbour/cargo/v1/cargov1connect"
	"github.com/anchoranger/harbour/gen/harbour/container/v1/containerv1connect"
	"github.com/anchoranger/harbour/gen/harbour/dashboard/v1/dashboardv1connect"
	"github.com/anchoranger/harbour/gen/harbour/notification/v1/notificationv1connect"
	"github.com/anchoranger/harbour/gen/harbour/shipping/list/v1/listv1connect"
	"github.com/anchoranger/harbour/gen/harbour/shipping/movement/v1/movementv1connect"
	"github.com/anchoranger/harbour/gen/harbour/task/v1/taskv1connect"
	"github.com/anchoranger/harbour/gen/harbour/tenant/v1/tenantv1connect"
	incidenthandler "github.com/anchoranger/harbour/internal/application/incident/handlers"
	notificationhandler "github.com/anchoranger/harbour/internal/application/notification/handlers"
	shippinghandler "github.com/anchoranger/harbour/internal/application/shipping/handlers"
	taskhandler "github.com/anchoranger/harbour/internal/application/task/handlers"
	tenanthandler "github.com/anchoranger/harbour/internal/application/tenant/handlers"

	"github.com/anchoranger/harbour/gen/harbour/auth/v1/authv1connect"
	authhandler "github.com/anchoranger/harbour/internal/application/auth/handlers"
	"github.com/anchoranger/harbour/internal/env"
	"github.com/anchoranger/harbour/internal/infrastructure/auth"
	"github.com/anchoranger/harbour/internal/infrastructure/database"
	"github.com/anchoranger/harbour/internal/infrastructure/interceptor"
)

func NewHandler(pool *database.Pool, redis *redis.Client, logger *otelzap.Logger, global env.GlobalConfig) http.Handler {
	checker := grpchealth.NewStaticChecker(
		authv1connect.AuthServiceName,
		incidentv1connect.IncidentServiceName,
		tenantv1connect.TenantServiceName,
		filev1connect.FileServiceName,
		cargov1connect.CargoServiceName,
		containerv1connect.ContainerServiceName,
		dashboardv1connect.UserDashboardServiceName,
		dashboardv1connect.DashboardServiceName,
		notificationv1connect.UserNotificationServiceName,
		notificationv1connect.AdminNotificationServiceName,
		listv1connect.ShippingListServiceName,
		movementv1connect.ShippingMovementServiceName,
		taskv1connect.TaskServiceName,
	)

	jwtManager := auth.NewJwtManager(auth.JwtConfiguration{
		AccessToken: auth.JwtTokenConfiguration{
			SecretKey: []byte(global.Jwt.Access.EncryptKey),
			ExpireIn:  time.Duration(global.Jwt.Access.ExpireSeconds) * time.Second,
		},
		RefreshToken: auth.JwtTokenConfiguration{
			SecretKey: []byte(global.Jwt.Refresh.EncryptKey),
			ExpireIn:  time.Duration(global.Jwt.Refresh.ExpireSeconds) * time.Second,
		},
	})
	authManager := auth.NewAuthManager(pool, redis, jwtManager)

	filestore := file.GetLocalFileStore(global.Filestore.Filepath)

	emailClient := email.NewClient(global.Smtp.Host, global.Smtp.Port, global.Smtp.Username, global.Smtp.Password, email.Address{Name: global.Smtp.FromName, Email: global.Smtp.FromMail}, global.Smtp.GetHeadersMap())

	redisRateLimiter := redis_rate.NewLimiter(redis)

	server := connect.NewServer(
		interceptor.NewRateLimitInterceptor(redisRateLimiter),
		interceptor.NewAuthInterceptor(authManager),
		validate.NewServerInterceptor(),
	)
	if global.Environment == env.DevEnvironment {
		grpcreflect.Register(server)
	}
	grpchealth.Register(server, checker)
	authv1connect.RegisterAuthServiceHandler(server, authhandler.NewHandler(pool, logger, authManager, emailClient, redisRateLimiter))
	incidentv1connect.RegisterIncidentServiceHandler(server, incidenthandler.NewHandler(pool, logger))
	tenantv1connect.RegisterTenantServiceHandler(server, tenanthandler.NewHandler(pool, logger))
	filev1connect.RegisterFileServiceHandler(server, filehandler.NewHandler(pool, logger, filestore))
	cargov1connect.RegisterCargoServiceHandler(server, cargohandler.NewHandler(pool, logger))
	containerv1connect.RegisterContainerServiceHandler(server, containerhandler.NewHandler(pool, logger))
	dashboardv1connect.RegisterUserDashboardServiceHandler(server, &dashboardv1connect.UnimplementedUserDashboardServiceHandler{})
	dashboardv1connect.RegisterDashboardServiceHandler(server, &dashboardv1connect.UnimplementedDashboardServiceHandler{})
	notificationv1connect.RegisterUserNotificationServiceHandler(server, notificationhandler.NewUserHandler(pool, logger))
	notificationv1connect.RegisterAdminNotificationServiceHandler(server, notificationhandler.NewAdminHandler(pool, logger))
	listv1connect.RegisterShippingListServiceHandler(server, shippinghandler.NewListHandler(pool, logger))
	movementv1connect.RegisterShippingMovementServiceHandler(server, shippinghandler.NewMovementHandler(pool, logger))
	taskv1connect.RegisterTaskServiceHandler(server, taskhandler.NewHandler(pool, logger))

	mux := http.NewServeMux()
	connecthttp.Mount(mux, server)

	return mux
}
