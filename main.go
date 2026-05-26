package main

import (
	"database/sql"
	"log/slog"
	"museum-app/internal/handlers"
	"museum-app/internal/repository"
	"net/http"
	"os"

	"github.com/go-playground/validator/v10"
	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	// Настройка централизованного логирования
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	dsn := "postgres://admin_db:secure_admin_pass@localhost:5439/museum_storage?sslmode=disable"
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		slog.Error("Ошибка инициализации драйвера", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	if err = db.Ping(); err != nil {
		slog.Error("База данных недоступна", "error", err)
		os.Exit(1)
	}
	slog.Info("Успешное подключение к PostgreSQL!")

	repo := repository.NewMuseumRepo(db)
	validate := validator.New()
	api := &handlers.APIHandler{Repo: repo, Validator: validate}

	mux := http.NewServeMux()
	mux.Handle("/api/login", handlers.LoggingMiddleware(http.HandlerFunc(api.Login)))

	// Защищенные роуты
	mux.Handle("/api/exhibits", handlers.LoggingMiddleware(handlers.AuthMiddleware(http.HandlerFunc(api.GetExhibits))))
	mux.Handle("/api/exhibits/move", handlers.LoggingMiddleware(handlers.AuthMiddleware(http.HandlerFunc(api.MoveExhibit))))
	mux.Handle("/api/exhibits/decommission", handlers.LoggingMiddleware(handlers.AuthMiddleware(http.HandlerFunc(api.DecommissionExhibit))))
	mux.Handle("/api/exhibits/restore", handlers.LoggingMiddleware(handlers.AuthMiddleware(http.HandlerFunc(api.RestoreExhibit))))
	mux.Handle("/api/exhibits/restoration", handlers.LoggingMiddleware(handlers.AuthMiddleware(http.HandlerFunc(api.SendToRestoration))))
	mux.Handle("/api/exhibits/movements", handlers.LoggingMiddleware(handlers.AuthMiddleware(http.HandlerFunc(api.GetMovements))))
	mux.Handle("/api/exhibits/restoration_log", handlers.LoggingMiddleware(handlers.AuthMiddleware(http.HandlerFunc(api.GetRestorationLog))))
	mux.Handle("/api/exhibits/pdf", handlers.LoggingMiddleware(http.HandlerFunc(api.ExportPDF)))
	mux.Handle("/api/authors", handlers.LoggingMiddleware(handlers.AuthMiddleware(http.HandlerFunc(api.GetAuthors))))
	mux.Handle("/api/exhibitions", handlers.LoggingMiddleware(handlers.AuthMiddleware(http.HandlerFunc(api.GetExhibitions))))
	mux.Handle("/api/movements/all", handlers.LoggingMiddleware(handlers.AuthMiddleware(http.HandlerFunc(api.GetAllMovements))))
	mux.Handle("/api/reports", handlers.LoggingMiddleware(handlers.AuthMiddleware(http.HandlerFunc(api.GetReports))))

	fs := http.FileServer(http.Dir("./static"))
	mux.Handle("/", handlers.LoggingMiddleware(fs))

	slog.Info("Сервер запущен на http://localhost:8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		slog.Error("Критическая ошибка сервера", "error", err)
	}
}
