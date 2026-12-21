package main

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

func main() {
	loadEnv()

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL не задан")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		log.Fatalf("не удалось создать пул соединений: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("база не отвечает: %v", err)
	}
	log.Println("✅ подключено к базе")

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Get("/health", healthHandler(pool))

	addr := ":8080"
	log.Printf("🚀 сервер запущен: http://localhost%s", addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatalf("сервер остановился с ошибкой: %v", err)
	}
}

// loadEnv читает переменные из .env, если файл есть.
// Ищет в текущей папке, потом на уровень выше (корень проекта).
// Если файла нет (например, на сервере), просто идёт дальше.
func loadEnv() {
	for _, path := range []string{".env", "../.env"} {
		err := godotenv.Load(path)
		if err == nil {
			log.Printf("переменные загружены из %s", path)
			return
		}
		if !errors.Is(err, fs.ErrNotExist) {
			log.Fatalf("не удалось прочитать %s: %v", path, err)
		}
	}
}

// healthHandler отвечает, жив ли сервер и доступна ли база.
func healthHandler(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()

		resp := map[string]string{"status": "ok", "db": "ok"}
		code := http.StatusOK

		if err := pool.Ping(ctx); err != nil {
			resp["status"] = "error"
			resp["db"] = "unavailable"
			code = http.StatusServiceUnavailable
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		if err := json.NewEncoder(w).Encode(resp); err != nil {
			log.Printf("не удалось отправить ответ: %v", err)
		}
	}
}
