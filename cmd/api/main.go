package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"
	"path/filepath"
	config "qwam/configs"
	"qwam/internal/project"
	"qwam/internal/shared/middleware"
	"qwam/internal/user"

	_ "github.com/go-sql-driver/mysql"
)

func main() {
	cfg := config.LoadConfig()
	db, err := sql.Open("mysql", cfg.GetDSN())
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		log.Fatal("db ping:", err)
	}

	userRepo := user.NewRepository(db)
	userSvc := user.NewService(userRepo)
	userHandler := user.NewHandler(userSvc)

	projectRepo := project.NewRepository(db)
	projectSvc := project.NewService(projectRepo)
	projectHandler := project.NewHandler(projectSvc)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "templates/index.html")
	})
	mux.Handle("GET /dashboard", middleware.RequireAuth(http.HandlerFunc(userHandler.Dashboard)))
	mux.Handle("POST /logout", middleware.RequireAuth(http.HandlerFunc(userHandler.Logout)))
	mux.Handle("GET /login", middleware.RequireGuest(http.HandlerFunc(userHandler.LoginPage)))
	mux.Handle("GET /register", middleware.RequireGuest(http.HandlerFunc(userHandler.RegisterPage)))
	mux.Handle("POST /login", http.HandlerFunc(userHandler.Login))
	mux.Handle("POST /register", http.HandlerFunc(userHandler.Register))

	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
	mux.HandleFunc("GET /plugin-assets/{key}/{file...}", func(w http.ResponseWriter, r *http.Request) {
		key := r.PathValue("key")
		rest := r.PathValue("file")
		base := filepath.Join("entities", "site", "plugin", key)
		full := filepath.Join(base, filepath.Clean("/"+rest))
		if _, err := os.Stat(full); err != nil {
			http.NotFound(w, r)
			return
		}
		http.ServeFile(w, r, full)
	})
	mux.Handle("GET /shared-assets/", http.StripPrefix("/shared-assets/", http.FileServer(http.Dir("entities/shared"))))

	mux.Handle("GET /api/slug/check", middleware.RequireAuth(http.HandlerFunc(projectHandler.CheckSlug)))
	mux.Handle("POST /projects", middleware.RequireAuth(http.HandlerFunc(projectHandler.Create)))
	mux.Handle("GET /api/projects", middleware.RequireAuth(http.HandlerFunc(projectHandler.List)))
	mux.Handle("GET /projects/{slug}", middleware.RequireAuth(http.HandlerFunc(projectHandler.ProjectPage)))
	mux.Handle("GET /project/{slug}", middleware.RequireAuth(http.HandlerFunc(projectHandler.ProjectPage)))
	mux.Handle("GET /project/{slug}/plugin/{key}", middleware.RequireAuth(http.HandlerFunc(projectHandler.PluginPage)))

	mux.Handle("GET /api/project/{slug}/plugin/{key}/init", middleware.RequireAuth(http.HandlerFunc(projectHandler.PluginInit)))
	mux.Handle("GET /api/project/{slug}/plugin/{key}/state", middleware.RequireAuth(http.HandlerFunc(projectHandler.PluginState)))
	mux.Handle("POST /api/project/{slug}/plugin/{key}/blob", middleware.RequireAuth(http.HandlerFunc(projectHandler.PluginBlob)))
	mux.Handle("POST /api/project/{slug}/plugin/{key}/status", middleware.RequireAuth(http.HandlerFunc(projectHandler.PluginStatus)))
	mux.Handle("POST /api/project/{slug}/plugin/{key}/reset", middleware.RequireAuth(http.HandlerFunc(projectHandler.PluginReset)))

	mux.Handle("GET /api/project/{slug}/shared/{entity}", middleware.RequireAuth(http.HandlerFunc(projectHandler.SharedGet)))
	mux.Handle("POST /api/project/{slug}/shared/{entity}", middleware.RequireAuth(http.HandlerFunc(projectHandler.SharedSet)))

	handler := middleware.LoadUser(userRepo)(mux)
	log.Printf("server started on :%s", cfg.ServerPort)
	if err := http.ListenAndServe(":"+cfg.ServerPort, handler); err != nil {
		log.Fatal(err)
	}
}
