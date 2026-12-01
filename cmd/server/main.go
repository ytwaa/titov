package main

import (
	"log"
	"net/http"

	"expense-tracker/internal/config"
	"expense-tracker/internal/handlers"
	"expense-tracker/internal/middleware"
	"expense-tracker/internal/repository"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	repo, err := repository.Open(cfg.DatabasePath)
	if err != nil {
		return err
	}
	defer func() {
		if err := repo.Close(); err != nil {
			log.Printf("закрытие базы: %v", err)
		}
	}()

	h, err := handlers.New(repo, repo, repo, cfg.SessionSecret)
	if err != nil {
		return err
	}

	mux := http.NewServeMux()

	mux.HandleFunc("GET /{$}", h.Home)
	mux.HandleFunc("GET /about", h.About)
	mux.HandleFunc("GET /ping", h.Ping)
	mux.HandleFunc("GET /debug/panic", h.DebugPanic)
	mux.HandleFunc("GET /register", h.RegisterForm)
	mux.HandleFunc("POST /register", h.Register)
	mux.HandleFunc("GET /login", h.LoginForm)
	mux.HandleFunc("POST /login", h.Login)
	mux.HandleFunc("POST /logout", h.Logout)
	mux.HandleFunc("GET /stats", middleware.Require(h.StatsPage))
	mux.HandleFunc("GET /api/stats/by-category", h.StatsByCategory)
	mux.HandleFunc("GET /api/stats/by-month", h.StatsByMonth)
	mux.HandleFunc("GET /expenses", middleware.Require(h.ListExpenses))
	mux.HandleFunc("POST /expenses", middleware.Require(h.CreateExpense))
	mux.HandleFunc("GET /expenses/{id}/edit", middleware.Require(h.EditExpense))
	mux.HandleFunc("POST /expenses/{id}/edit", middleware.Require(h.UpdateExpense))
	mux.HandleFunc("GET /expenses/{id}/delete", middleware.Require(h.ConfirmDelete))
	mux.HandleFunc("POST /expenses/{id}/delete", middleware.Require(h.DeleteExpense))
	mux.HandleFunc("GET /export", middleware.Require(h.ExportCSV))
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.Dir("web/static"))))

	handler := middleware.Logging(
		middleware.Recover(h.ServerError,
			middleware.LoadUser(cfg.SessionSecret, repo, middleware.Dispatch(mux, http.HandlerFunc(h.NotFound))),
		),
	)
	addr := ":" + cfg.Port
	log.Printf("сервер запущен: http://localhost%s", addr)
	return http.ListenAndServe(addr, handler)
}
