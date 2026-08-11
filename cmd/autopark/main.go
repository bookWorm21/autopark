package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os/signal"
	"syscall"

	"autopark/internal/config"
	auth_queries "autopark/internal/gen/queries/auth"
	driver_queries "autopark/internal/gen/queries/driver"
	enterprise_queries "autopark/internal/gen/queries/enterprise"
	vehicle_queries "autopark/internal/gen/queries/vehicle"
	driver_handlers "autopark/internal/http-server/handlers/driver"
	enterprise_handlers "autopark/internal/http-server/handlers/enterprise"
	"autopark/internal/http-server/handlers/vehicle"
	"autopark/internal/pkg/auth"
	"autopark/internal/pkg/postgres"
	"autopark/pkg/logger"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(),
		syscall.SIGINT,
		syscall.SIGTERM,
	)
	defer stop()

	configPath := config.DefaultConfigPath
	configFlag := flag.String("config", "", "path to app configuration")
	if configFlag != nil && *configFlag != "" {
		configPath = *configFlag
	}

	cfg, err := config.LoadConfig(configPath)
	if err != nil {
		log.Fatal(err)
	}

	l, err := logger.NewZapLogger(cfg.Log.Level, cfg.Env)

	pgPool, err := postgres.NewPool(ctx, cfg.DB)
	if err != nil {
		l.Fatal(ctx, "failed to connect to database", logger.Error(err))
	}

	vehicleQueries := vehicle_queries.New(pgPool)
	driverQueries := driver_queries.New(pgPool)
	entepriseQueries := enterprise_queries.New(pgPool)
	authQueries := auth_queries.New(pgPool)

	authService, err := auth.NewAuth(ctx, cfg.Auth, authQueries)
	if err != nil {
		l.Fatal(ctx, "authService error", logger.Error(err))
	}

	vehicleHandlers := vehicle.MakeHandlers(vehicleQueries)
	driverHandlers := driver_handlers.MakeHandlers(driverQueries)
	enterpriseHandlers := enterprise_handlers.MakeHandlers(entepriseQueries)
	// TODO: вынести логику:
	/*
		1) startup (appStartup) или bootstrap (appBootstrap),
		2) routeing
		3) Services (without transport logic)
		4) придумать подход с доставанием и парсингом url параметров, паттерны как с композером
		5) типизация/документация api, попробовать генерацию из chi (yaml формат)
		6) обратить внимание на транзакции
	*/
	r := chi.NewRouter().
		With(render.SetContentType(render.ContentTypeJSON)).
		With(authService.Middleware())

	r.Get("/vehicles", vehicleHandlers.GetManagerVehicles())

	r.Get("/vehicles/{id}", vehicleHandlers.GetByID())

	r.Delete("/vehicles/{id}", vehicleHandlers.DeleteByID())

	r.Get("/vehicles_models", vehicleHandlers.AllModels())

	r.Post("/vehicles", vehicleHandlers.Create())

	r.Put("/vehicles/{id}", vehicleHandlers.UpdateByID())

	r.Get("/drivers/{id}", driverHandlers.GetByID())

	r.Get("/drivers", driverHandlers.GetManagerDrivers())

	r.Get("/enterprises/{id}", enterpriseHandlers.GetByID())

	r.Delete("/enterprises/{id}", enterpriseHandlers.DeleteByID())

	r.Get("/enterprises", enterpriseHandlers.GetManagerEnterprises())

	r.Post("/enterprises", enterpriseHandlers.Create())

	r.Put("/enterprises/{id}", enterpriseHandlers.UpdateByID())

	go func() {
		l.Error(ctx, fmt.Sprintf("starting http server on :%d", cfg.AppPort))
		if serveHttpErr := http.ListenAndServe(fmt.Sprintf(":%d", cfg.AppPort), r); serveHttpErr != nil {
			l.Fatal(ctx, fmt.Sprintf("failed server http server: %v", serveHttpErr))
		}
	}()

	<-ctx.Done()
	l.Error(ctx, "stopping server")
	// TODO: graceful stop
}
