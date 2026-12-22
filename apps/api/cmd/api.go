package main

import (
	"context"
	"fmt"
	"net/http"
	"time"

	authHandler "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/infrastructure"
	cardsHandler "github.com/ErickLabrada/PodLoom/apps/api/internal/cards/infrastructure"
	permissionsHandler "github.com/ErickLabrada/PodLoom/apps/api/internal/permissions/infrastructure"
	projectsHandler "github.com/ErickLabrada/PodLoom/apps/api/internal/projects/infrastructure"
	reviewsHandler "github.com/ErickLabrada/PodLoom/apps/api/internal/reviews/infrastructure"
	rolesHandler "github.com/ErickLabrada/PodLoom/apps/api/internal/roles/infrastructure"
	usersHandler "github.com/ErickLabrada/PodLoom/apps/api/internal/users/infrastructure"

	"github.com/ErickLabrada/PodLoom/apps/api/internal/common/infrastructure"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

func (app *application) mount() http.Handler {
	r := chi.NewRouter()

	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"http://localhost:5173"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "api-key"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Use(middleware.Timeout(60 * time.Second))

	app.mountServices(r)
	return r
}

func (app *application) run(h http.Handler) error {

	srv := http.Server{
		Addr:              app.container.Config.Addr,
		Handler:           h,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		ReadHeaderTimeout: 2 * time.Second,
		IdleTimeout:       time.Minute,
		MaxHeaderBytes:    1 << 20,
	}

	fmt.Printf("Server started at port %s", app.container.Config.Addr)
	err := srv.ListenAndServe()

	if err != nil && err != http.ErrServerClosed {
		return err
	}
	return nil

}

func (app *application) healthCheckHandler(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	if err := app.container.Db.Ping(ctx); err != nil {
		fmt.Print("healthcheck failed")
		http.Error(w, "database unreachable", http.StatusServiceUnavailable)
		return
	}

	if err := app.container.Cache.Ping(ctx); err != nil {
		fmt.Print("healthcheck failed")
		http.Error(w, "cache unreachable", http.StatusServiceUnavailable)
		return
	}

	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("OK"))
}

func (app *application) mountServices(r *chi.Mux) error {

	r.Get("/health", app.healthCheckHandler)

	r.Mount(authHandler.Register(app.container))
	r.Mount(usersHandler.Register(app.container))
	r.Mount(rolesHandler.Register(app.container))
	r.Mount(permissionsHandler.Register(app.container))
	r.Mount(projectsHandler.Register(app.container))
	r.Mount(cardsHandler.Register(app.container))
	r.Mount(reviewsHandler.Register(app.container))

	return nil
}

type application struct {
	container *infrastructure.Container
}
